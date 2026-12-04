package store

import (
 "database/sql"
 "errors"
 "fmt"
 "strings"
 "time"
)

// All writes in a simplified dossier pass the same validation, revisions,
// historical indexing and automatic events as the existing record API.
// A company, application or contact is never committed separately from the
// operation that requested its creation.
func (s *Store) Repertoire(action string, in Obj) (Obj,error) {
 for k,v := range in {
  switch k {
  case "rev","appRev","offerRev","eventRev":
   if Rev(Obj{"rev":v})<0 { return nil,errors.New("révision invalide") }
  default:
   if x,ok:=v.(string); !ok || len(x)>1000000 || strings.ContainsRune(x,0) { return nil,fmt.Errorf("champ invalide : %s",k) }
  }
 }
 tx,e:=s.DB.Begin(); if e!=nil{return nil,e}; defer tx.Rollback()
 var out Obj
 switch action {
 case "offer": out,e=rpOffer(tx,in)
 case "apply","status": out,e=rpApplicationAction(tx,action,in)
 case "exchange": out,e=rpExchange(tx,in)
 default: return nil,ErrMissing
 }
 if e!=nil{return nil,e}
 if e=tx.Commit();e!=nil{return nil,e}
 return out,nil
}

func rpName(x string) string { return strings.Join(strings.Fields(x)," ") }
func rpEqual(a,b string) bool { return strings.EqualFold(rpName(a),rpName(b)) }
func rpRev(in Obj,key string) int64 { return Rev(Obj{"rev":in[key]}) }
func rpDate(x string) error {
 if x=="" { return nil }
 d,e:=time.Parse("2006-01-02",x)
 if e!=nil || d.Format("2006-01-02")!=x {return errors.New("date invalide")}
 return nil
}
func rpToday(tx *sql.Tx)(string,error){ d,e:=profileToday(tx);return d.Format("2006-01-02"),e }
func rpRead(tx *sql.Tx,k,id string,rev int64)(Obj,error){
 if id=="" {return nil,ErrMissing}
 o,e:=read(tx,k,id);if e!=nil{return nil,e}
 if Text(o,"state")=="trash" {return nil,errors.New("restaurer la fiche avant modification")}
 if e=checkMutable(tx,id);e!=nil{return nil,e}
 if rev!=Rev(o){return nil,ErrConflict}
 return o,nil
}
func rpCompany(tx *sql.Tx,name,preferred string)(Obj,error){
 name=rpName(name)
 if name=="" || len(name)>4096{return nil,errors.New("société requise")}
 if preferred!="" {
  c,e:=read(tx,"companies",preferred)
  if e==nil && Text(c,"state")!="trash" && rpEqual(Text(c,"name"),name) && checkMutable(tx,preferred)==nil{return c,nil}
 }
 rows,e:=list(tx,"companies");if e!=nil{return nil,e}
 var found Obj
 for _,c:=range rows {
  id:=Text(c,"id")
  if Text(c,"state")=="trash" || !rpEqual(Text(c,"name"),name) || checkMutable(tx,id)!=nil {continue}
  if found!=nil{return nil,errors.New("plusieurs sociétés portent ce nom ; sélectionner ou rapprocher les fiches dans les outils avancés")}
  found=c
 }
 if found!=nil{return found,nil}
 return saveRecordTx(tx,"companies","",Obj{"name":name},nil)
}
func rpApp(tx *sql.Tx,offer Obj,in Obj)(Obj,error){
 id:=Text(in,"app")
 if id!="" {
  a,e:=rpRead(tx,"apps",id,rpRev(in,"appRev"));if e!=nil{return nil,e}
  if Text(a,"offer")!=Text(offer,"id")||Text(a,"company")!=Text(offer,"company"){return nil,errors.New("candidature étrangère au dossier")}
  return a,nil
 }
 var n int
 if e:=tx.QueryRow("SELECT count(*) FROM links l JOIN entities e ON e.id=l.id WHERE l.field='offer' AND l.target=? AND e.kind='apps' AND e.state<>'trash'",Text(offer,"id")).Scan(&n);e!=nil{return nil,e}
 if n!=0{return nil,ErrConflict}
 return nil,nil
}
func rpSaveApplied(tx *sql.Tx,offer,a Obj,day string)(Obj,error){
 if e:=rpDate(day);e!=nil{return nil,e}
 now,e:=rpToday(tx);if e!=nil{return nil,e}
 if day>now{return nil,errors.New("date de candidature future")}
 if a==nil {
  if day==""{return nil,nil}
  return saveRecordTx(tx,"apps","",Obj{"title":Text(offer,"title"),"company":Text(offer,"company"),"offer":Text(offer,"id"),"type":"Réponse à une annonce","date":day,"status":"Envoyée"},nil)
 }
 if Text(a,"date")==day{return a,nil}
 patch:=Obj{"rev":Rev(a),"date":day}
 if day==""{patch["status"]="Brouillon";patch["closed"]=""}else if Text(a,"status")=="Brouillon"||Text(a,"date")==""{patch["status"]="Envoyée";patch["closed"]=""}
 return saveRecordTx(tx,"apps",Text(a,"id"),patch,nil)
}
func rpOffer(tx *sql.Tx,in Obj)(Obj,error){
 id:=Text(in,"id")
 var old,a Obj
 var e error
 if id!=""{
  old,e=rpRead(tx,"offers",id,rpRev(in,"rev"));if e!=nil{return nil,e}
  a,e=rpApp(tx,old,in);if e!=nil{return nil,e}
 }else if Text(in,"app")!=""{return nil,errors.New("candidature inattendue")}
 title,text:=strings.TrimSpace(Text(in,"title")),Text(in,"text")
 if title==""||strings.TrimSpace(text)==""||len(title)>10000{return nil,errors.New("titre et texte intégral requis")}
 if e=rpDate(Text(in,"date"));e!=nil{return nil,e}
 if e=rpDate(Text(in,"applied"));e!=nil{return nil,e}
 c,e:=rpCompany(tx,Text(in,"company"),Text(old,"company"));if e!=nil{return nil,e}
 cid:=Text(c,"id")
 if old!=nil && Text(old,"company")!=cid {
  var n int
  if e=tx.QueryRow("SELECT count(*) FROM links WHERE target=?",id).Scan(&n);e!=nil{return nil,e}
  if n!=0{return nil,errors.New("annonce déjà liée : changement de société à traiter dans les outils avancés")}
 }
 patch:=Obj{"title":title,"text":text,"date":Text(in,"date"),"company":cid}
 if id!="" {patch["rev"]=Rev(old)}
 if id=="" {patch["publication"]="Inconnu";patch["interest"]="À étudier";patch["collected"],e=rpToday(tx);if e!=nil{return nil,e}}
 offer,e:=saveRecordTx(tx,"offers",id,patch,nil);if e!=nil{return nil,e}
 a,e=rpSaveApplied(tx,offer,a,Text(in,"applied"));if e!=nil{return nil,e}
 return Obj{"id":Text(offer,"id"),"company":cid,"app":Text(a,"id")},nil
}
func rpApplicationAction(tx *sql.Tx,action string,in Obj)(Obj,error){
 o,e:=rpRead(tx,"offers",Text(in,"offer"),rpRev(in,"offerRev"));if e!=nil{return nil,e}
 a,e:=rpApp(tx,o,in);if e!=nil{return nil,e}
 if action=="apply" {
  if Text(in,"applied")==""{return nil,errors.New("date de candidature requise")}
  a,e=rpSaveApplied(tx,o,a,Text(in,"applied"));if e!=nil{return nil,e}
 }else{
  if a==nil || Text(a,"date")=="" {return nil,errors.New("candidature non envoyée")}
  status:=Text(in,"status")
  if !validApplicationStatus(status) || status=="Brouillon" {return nil,errors.New("statut invalide")}
  day,e:=rpToday(tx);if e!=nil{return nil,e}
  if status!=Text(a,"status"){
   patch:=Obj{"rev":Rev(a),"status":status,"closed":""}
   if closedStatus(status){patch["closed"]=day}
   a,e=saveRecordTx(tx,"apps",Text(a,"id"),patch,nil);if e!=nil{return nil,e}
  }
  if n:=strings.TrimSpace(Text(in,"note"));n!=""{
   _,e=saveRecordTx(tx,"events","",Obj{"title":"Note de suivi","type":"Note de suivi","date":day,"notes":n,"company":Text(o,"company"),"offer":Text(o,"id"),"app":Text(a,"id")},nil)
   if e!=nil{return nil,e}
  }
 }
 return Obj{"id":Text(o,"id"),"app":Text(a,"id")},nil
}
func rpContact(tx *sql.Tx,cid,name,email,phone,preferred string)(Obj,error){
 name=rpName(name);email=strings.TrimSpace(email);phone=strings.TrimSpace(phone)
 if name=="" {
  if email!=""||phone!=""{return nil,errors.New("nom du contact requis")}
  return nil,nil
 }
 if len(name)>4096 || len(email)>4096 || len(phone)>4096{return nil,errors.New("coordonnée trop longue")}
 rows,e:=list(tx,"contacts");if e!=nil{return nil,e}
 var found Obj
 for _,p:=range rows{
  ids:=Strings(p["companies"])
  if Text(p,"state")=="trash"||len(ids)!=1||ids[0]!=cid||!rpEqual(Text(p,"first")+" "+Text(p,"last"),name)||checkMutable(tx,Text(p,"id"))!=nil{continue}
  if Text(p,"id")==preferred{found=p;break}
  if found!=nil{return nil,errors.New("plusieurs interlocuteurs portent ce nom ; vérifier les fiches existantes")}
  found=p
 }
 if found==nil {
  return saveRecordTx(tx,"contacts","",Obj{"last":name,"companies":[]string{cid},"emails":Strings([]any{email}),"phones":Strings([]any{phone})},nil)
 }
 patch:=Obj{"rev":Rev(found)}
 if email!=""&&len(Strings(found["emails"]))==0{patch["emails"]=[]string{email}}
 if phone!=""&&len(Strings(found["phones"]))==0{patch["phones"]=[]string{phone}}
 if len(patch)==1{return found,nil}
 return saveRecordTx(tx,"contacts",Text(found,"id"),patch,nil)
}
var rpTypes=map[string]string{"phone":"Entretien téléphonique","video":"Visioconférence","users":"Entretien physique","mail":"Courriel","note":"Autre échange","clock":"Relance"}
func rpExchange(tx *sql.Tx,in Obj)(Obj,error){
 o,e:=rpRead(tx,"offers",Text(in,"offer"),rpRev(in,"offerRev"));if e!=nil{return nil,e}
 a,e:=rpApp(tx,o,in);if e!=nil{return nil,e}
 oid,cid,aid:=Text(o,"id"),Text(o,"company"),Text(a,"id")
 kind,typ:=Text(in,"kind"),rpTypes[Text(in,"type")]
 if typ==""{return nil,errors.New("nature d'échange invalide")}
 day,clock:=Text(in,"date"),Text(in,"time")
 if day==""{return nil,errors.New("date requise")};if e=rpDate(day);e!=nil{return nil,e}
 if clock!=""{if _,e=time.Parse("15:04",clock);e!=nil{return nil,errors.New("heure invalide")}}
 planned:=Text(in,"planned")=="1"
 if !planned && Text(in,"planned")!="0"{return nil,errors.New("état d'échange invalide")}
 now,e:=rpToday(tx);if e!=nil{return nil,e}
 if !planned&&day>now{return nil,errors.New("un échange réalisé ne peut pas être futur")}
 id:=Text(in,"id")
 var old Obj
 var oldContacts []string
 if id!="" {
  if kind!="events"&&kind!="tasks"{return nil,errors.New("nature de fiche invalide")}
  old,e=rpRead(tx,kind,id,rpRev(in,"eventRev"));if e!=nil{return nil,e}
  if Text(old,"offer")!=oid||Text(old,"company")!=cid||Text(old,"automatic")=="true"{return nil,errors.New("échange étranger ou protégé")}
  if kind=="events"&&planned{return nil,errors.New("un échange réalisé ne peut pas devenir un rendez-vous prévu")}
  if kind=="tasks"&&(Text(old,"status")=="Terminée"||Text(old,"status")=="Annulée"||Text(old,"recurrence")!=""){return nil,errors.New("rendez-vous terminé, annulé ou récurrent : modification refusée")}
  oldContacts=Strings(old["contacts"])
 }
 preferred:="";if len(oldContacts)>0{preferred=oldContacts[0]}
 p,e:=rpContact(tx,cid,Text(in,"contact"),Text(in,"email"),Text(in,"phone"),preferred);if e!=nil{return nil,e}
 contacts:=[]string{}
 if p!=nil {contacts=append(contacts,Text(p,"id"))}
 if len(oldContacts)>1 {for _,c:=range oldContacts[1:]{if c!=Text(p,"id"){contacts=append(contacts,c)}}}
 rec:=Obj{"title":typ,"type":typ,"date":day,"time":clock,"notes":Text(in,"note"),"company":cid,"offer":oid,"app":aid,"contacts":contacts}
 if old!=nil && Text(old,"app")!="" {rec["app"]=Text(old,"app")}
 if planned {
  rec["status"]="À faire"
  if id!="" {rec["rev"]=Rev(old);rec["status"]=Text(old,"status")}
  _,e=saveRecordTx(tx,"tasks",id,rec,nil)
 }else{
  if id!=""&&kind=="tasks" {
   patch:=Obj{"rev":Rev(old),"status":"Terminée","completedDate":day}
   _,e=saveRecordTx(tx,"tasks",id,patch,nil)
   if e!=nil{return nil,e}
   rec["task"]=id;id=""
  }
  if id!=""{rec["rev"]=Rev(old)}
  if Text(rec,"app")!=""&&oneOf(Text(in,"type"),"phone","video","users"){rec["milestone"]="interview"}
  _,e=saveRecordTx(tx,"events",id,rec,nil)
 }
 if e!=nil{return nil,e}
 if a!=nil&&Text(a,"date")!=""&&Text(a,"status")=="Envoyée"&&oneOf(Text(in,"type"),"phone","video","users")&&(old==nil||Text(old,"app")==""||Text(old,"app")==aid) {
  _,e=saveRecordTx(tx,"apps",aid,Obj{"rev":Rev(a),"status":"Entretiens"},nil);if e!=nil{return nil,e}
 }
 return Obj{"id":oid},nil
}

// All previously used company tags remain reusable even after dissociation.
// Versions already participate in native backups and portable exports.
func (s *Store) RepertoireTags()([]string,error){
 rows,e:=s.DB.Query("SELECT DISTINCT j.value FROM versions v JOIN entities x ON x.id=v.id AND x.kind='companies', json_each(v.snapshot,'$.tags') j WHERE j.type='text' UNION SELECT DISTINCT json_extract(v.snapshot,'$.tag') FROM versions v JOIN entities x ON x.id=v.id AND x.kind='companies' WHERE json_type(v.snapshot,'$.tag')='text' ORDER BY 1")
 if e!=nil{return nil,e};defer rows.Close()
 out:=[]string{};seen:=map[string]bool{}
 for rows.Next(){var v string;if e=rows.Scan(&v);e!=nil{return nil,e};v=rpName(v);key:=strings.ToLower(v);if v!=""&&!seen[key]{seen[key]=true;out=append(out,v)}}
 return out,rows.Err()
}
