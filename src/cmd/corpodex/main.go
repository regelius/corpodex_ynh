package main

import (
	"bufio"
	"context"
	"corpodex/internal/deployment"
	"corpodex/internal/document"
	"corpodex/internal/driver"
	"corpodex/internal/portablecrypt"
	"corpodex/internal/server"
	"corpodex/internal/store"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func main() {
	if (len(os.Args) == 3 && (os.Args[1] == document.PDFWorkerArg || os.Args[1] == document.PDFProbeArg)) || (len(os.Args) == 4 && os.Args[1] == document.PDFRenderArg) {
		page := 0
		if os.Args[1] == document.PDFRenderArg {
			var err error
			page, err = strconv.Atoi(os.Args[3])
			if err != nil || page < 1 || page > 10000 {
				os.Exit(125)
			}
		}
		if e := document.RunPDFWorker(os.Args[2], os.Args[1] == document.PDFProbeArg, page); e != nil {
			os.Exit(125)
		}
		os.Exit(0)
	}

	dir := flag.String("data", "./data", "répertoire privé")
	listen := flag.String("listen", "127.0.0.1:8765", "adresse locale")
	origin := flag.String("origin", "http://127.0.0.1:8765", "origine publique exacte")
	prefix := flag.String("prefix", "", "chemin d'installation")
	activated := flag.Bool("systemd-socket", false, "socket Unix prive transmis par systemd")
	initOwner := flag.String("init-owner", "", "créer le compte (mot de passe stdin)")
	initLanguage := flag.String("init-language", "", "langue initiale du profil (fr ou en)")
	resetOwner := flag.Bool("reset-owner-password", false, "récupération administrateur hors ligne, mot de passe stdin")
	resetMFA := flag.Bool("reset-totp", false, "désactiver TOTP pendant la récupération explicite")
	decrypt := flag.String("decrypt-archive", "", "décrypter une archive .cdx ; mot de passe stdin")
	output := flag.String("output", "", "fichier ZIP de destination (nouveau)")
	enablePDF := flag.Bool("enable-pdf-extraction", false, "activer extraction PDF uniquement si isolation reussie")
	enableMail := flag.Bool("enable-local-mail", false, "autoriser les rappels via SMTP local sur 127.0.0.1:25 (opt-in applicatif supplementaire)")
	nativeBackup := flag.String("native-backup", "", "sauvegarde technique hors ligne vers nouveau repertoire")
	nativeVerify := flag.String("verify-native-backup", "", "verification des empreintes de sauvegarde")
	nativeRestore := flag.String("native-restore", "", "restaurer sauvegarde technique vers nouveau -data")
	version := flag.Bool("version", false, "version du binaire")
	checkInstance := flag.Bool("check-instance", false, "verifier une instance hors ligne, sous verrou exclusif")
	flag.Parse()
	if *initLanguage != "" && (*initOwner == "" || (*initLanguage != "fr" && *initLanguage != "en")) {
		log.Fatal("-init-language exige -init-owner et fr ou en")
	}
	if *version {
		if flag.NFlag() != 1 {
			log.Fatal("-version doit etre utilise seul")
		}
		fmt.Println(server.Version)
		return
	}
	syscall.Umask(0077)
	modes := 0
	for _, v := range []bool{*decrypt != "", *nativeBackup != "", *nativeVerify != "", *nativeRestore != "", *initOwner != "", *resetOwner, *checkInstance} {
		if v {
			modes++
		}
	}
	if modes > 1 || (*activated && modes > 0) {
		log.Fatal("modes incompatibles")
	}
	if *nativeVerify != "" {
		if e := store.VerifyNativeBackup(*nativeVerify); e != nil {
			log.Fatal(e)
		}
		fmt.Println("Empreintes de sauvegarde valides.")
		return
	}
	if *nativeRestore != "" {
		if e := store.RestoreNativeBackup(*nativeRestore, *dir); e != nil {
			log.Fatal(e)
		}
		fmt.Println("Restauration technique effectuee.")
		return
	}
	if *decrypt != "" {
		if *output == "" {
			log.Fatal("-output requis")
		}
		p, e := bufio.NewReader(os.Stdin).ReadString('\n')
		if e != nil && p == "" {
			log.Fatal("mot de passe requis")
		}
		in, e := os.Open(*decrypt)
		if e != nil {
			log.Fatal(e)
		}
		defer in.Close()
		out, e := os.OpenFile(*output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			log.Fatal(e)
		}
		e = portablecrypt.Decrypt(in, out, strings.TrimRight(p, "\r\n"))
		ce := out.Close()
		if e != nil || ce != nil {
			os.Remove(*output)
			log.Fatal("déchiffrement refusé")
		}
		fmt.Println("ZIP déchiffré.")
		return
	}
	if e := deployment.Validate(driver.LocalTest, *listen, *origin, *prefix, *activated); e != nil {
		log.Fatal(e)
	}
	var e error
	if *resetMFA && !*resetOwner {
		log.Fatal("-reset-totp exige -reset-owner-password")
	}
	if *resetOwner && *initOwner != "" {
		log.Fatal("actions incompatibles")
	}
	if *nativeBackup != "" || *checkInstance || *resetOwner {
		if st, e := os.Lstat(filepath.Join(*dir, "corpodex.sqlite")); e != nil || !st.Mode().IsRegular() {
			log.Fatal("base source absente ou invalide")
		}
	}
	if e = os.MkdirAll(*dir, 0700); e != nil {
		log.Fatal(e)
	}
	lock, e := os.OpenFile(filepath.Join(*dir, "instance.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		log.Fatal(e)
	}
	defer lock.Close()
	if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		log.Fatal("instance déjà ouverte : arrêter le service")
	}
	s, e := store.Open(*dir)
	if e != nil {
		log.Fatal(e)
	}
	defer s.DB.Close()
	if *checkInstance {
		diag, err := s.CheckIntegrity()
		var n int
		ownerErr := s.DB.QueryRow("SELECT count(*) FROM meta WHERE key IN ('owner','password')").Scan(&n)
		issues, ok := diag["documentIssues"].([]store.Obj)
		if err != nil || ownerErr != nil || n != 2 || diag["critical"] == true || !ok || len(issues) > 0 {
			log.Fatal("integrite de l'instance invalide")
		}
		fmt.Println("Instance verifiee : " + server.Version)
		return
	}
	if *nativeBackup != "" {
		if e := s.NativeBackup(*nativeBackup); e != nil {
			log.Fatal(e)
		}
		fmt.Println("Sauvegarde technique verifiee.")
		return
	}
	if *initOwner != "" || *resetOwner {
		p, e := bufio.NewReader(os.Stdin).ReadString('\n')
		if e != nil && p == "" {
			log.Fatal("mot de passe requis sur stdin")
		}
		if *resetOwner {
			e = server.ResetOwner(context.Background(), s, strings.TrimRight(p, "\r\n"), *resetMFA)
		} else {
			e = server.InitOwnerLanguage(context.Background(), s, *initOwner, strings.TrimRight(p, "\r\n"), *initLanguage)
		}
		if e != nil {
			log.Fatal(e)
		}
		fmt.Println("Opération propriétaire effectuée.")
		return
	}
	var n int
	if e = s.DB.QueryRow("SELECT count(*) FROM meta WHERE key='owner'").Scan(&n); e != nil || n != 1 {
		log.Fatal("initialiser le compte avec -init-owner")
	}
	h, e := server.New(s, *origin, *prefix)
	if e != nil {
		log.Fatal(e)
	}
	if *enablePDF {
		stage := filepath.Join(*dir, "staging")
		if e = os.MkdirAll(stage, 0700); e == nil {
			e = document.ProbePDF(context.Background(), stage)
		}
		if e == nil {
			h.PDFExtraction = true
			log.Print("PDF extraction: isolation probe successful")
		} else {
			log.Print("PDF extraction disabled: isolation unavailable")
		}
	}
	if *enableMail {
		h.LocalMail = true
	}
	srv := &http.Server{Addr: *listen, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 60 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32768}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go h.RunMaintenance(ctx)
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(c)
	}()
	if *activated {
		listener, err := deployment.ActivatedListener()
		if err != nil {
			log.Fatal(err)
		}
		defer listener.Close()
		log.Printf("Corpodex %s : socket Unix prive", server.Version)
		e = srv.Serve(listener)
	} else {
		log.Printf("Corpodex %s sur %s ; localtest=%v", server.Version, *listen, driver.LocalTest)
		e = srv.ListenAndServe()
	}
	if e != nil && e != http.ErrServerClosed {
		log.Fatal(e)
	}
}
