from pathlib import Path
import sys,re
if len(sys.argv)!=3 or sys.argv[2]!="--rebuild-historical-prototype":
 raise SystemExit("Historical adapter only; do not overwrite the current application. Use the build scripts.")
p=Path(sys.argv[1]);s=p.read_text();css=s.split('<style>',1)[1].split('</style>',1)[0];js=s.split('<script>',1)[1].split('</script>',1)[0]
js=re.sub(r'const demo=\{companies:\[.*?\],archives:\[\]\};', 'const demo={companies:[],contacts:[],offers:[],apps:[],events:[],tasks:[],docs:[],campaigns:[],archives:[]};',js,flags=re.S)
assert 'Asteria Énergies' not in js
js=re.sub(r'function initial\(n\)\{.*?\n',"function initial(n){let a=makeSpace('Bureau',[]);return {spaces:[a],space:a.id,dark:true,layout:0,focus:false,railBottom:false,showDesktop:false,visited:false,pins:[]}}\n",js,count=1)
js=js.replace("const statuses=['À préparer','Envoyée','Contact','Entretien','Proposition','Refusée','Clôturée'];", "const statuses=['Brouillon','Envoyée',\"En cours d’étude\".replace('’',\"'\"),'Entretiens','Proposition reçue','Acceptée','Refusée par entreprise','Refusée par candidat','Retirée','Sans réponse'];")
js=js.replace("const types=['Courriel','Appel','Entretien','Candidature','Annonce','Rencontre','Note','Relance','LinkedIn','Décision'];","const types=['Courriel','Appel','Rencontre','Visioconférence','LinkedIn','Autre message','Entretien','Candidature','Document transmis','Événement professionnel','Note','Autre'];")
js=js.replace("const modules=[", "const modules=[['campaigns','Campagnes','folder'],['events','Échanges','note'],['statistics','Statistiques','grid'],['archives','Archives','folder'],['settings','Paramètres','menu'],['notifications','Notifications','mail'],")
js=js.replace("const collection={", "const collection={campaign:'campaigns',")
js=js.replace("const labels={", "const labels={campaign:'Campagne',")
js=js.replace("const kinds={", "const kinds={campaigns:'folder',campaign:'folder',events:'note',statistics:'grid',archives:'folder',settings:'menu',notifications:'mail',")
# expose module list, not crowded circular choices
js=js.replace("if(p==='directory')return modules.filter(m=>['companies','contacts','offers','apps','docs','agenda'].includes(m[0])).map(([k,t,i])=>[i,t,'module:'+k]);", "if(p==='directory')return [['building','Entreprises','module:companies'],['people','Contacts','module:contacts'],['brief','Annonces','module:offers'],['folder','Candidatures','module:apps'],['calendar','Agenda','module:agenda'],['note','Tous les modules','module-menu']];")
js=js.replace("['reset','Réinitialiser démo','reset-demo']", "['menu','Paramètres','module:settings']")
js=js.replace("${ib('info','Aide et commandes','help')}", "${ib('mail','Notifications','module:notifications')}${ib('menu','Paramètres','module:settings')}${ib('info','Aide et commandes','help')}${ib('close','Déconnexion','logout')}")
js=js.replace("part.className='motion-slice'", "part.className='motion-slice'")
js=js.replace("if(!snap||!target||matchMedia", "if(preferences.animations===false||!snap||!target||matchMedia")
js=js.replace("function action(s,el)","function v5Action(s,el)").replace("function body(w)","function v5Body(w)").replace("function formHTML(m)","function v5FormHTML(m)").replace("function saveForm(form)","function v5SaveForm(form)").replace("function render()", "function v5Render()")
js=js.replace("function allResults(q)","function v5AllResults(q)")
js=js.replace("function title(w)","function v5Title(w)")
js=js.replace("function listContents(w)","function v5ListContents(w)")
js=js.replace("function docContent(w)","function v5DocContent(w)")
# disable prototype routes, fix direct status update
js=js.replace("if(k==='status'){let o=get('apps',id);if(o)o.status=el.value;render();toast('Statut actualisé')}","if(k==='status'){updateStatus(id,el.value)}")
js=js.replace("La base de démonstration", "la base locale").replace("la même base de démonstration", "la même base de données").replace("Prototype autonome. Les données et les bureaux sont conservés en mémoire pendant la session. Un rechargement réinitialise la démonstration. Pas de connexion au serveur.","Version de développement locale. Les données et les préférences sont enregistrées sur le serveur. Voir le rapport de conformité pour les limites.")
js=js.replace("render();\n})();", "boot();\n})();")
js=js.replace('function chronoContent(w,events,global)', 'function v5ChronoContent(w,events,global)').replace('chronoContent(w,','businessChronos(w,')
# augment inside IIFE before events register
at=js.index("document.addEventListener('click'")
js=js[:at]+Path('web/integration.ts').read_text()+"\n"+js[at:]
# ensure no inline JS, no external resources
Path('web/style.css').write_text(css+Path('web/extra.css').read_text());Path('web/app.ts').write_text('// @ts-nocheck\n'+js)
Path('web/index.html').write_text('<!doctype html><html lang="fr"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Corpodex</title><link rel="stylesheet" href="style.css"></head><body><main class="shell dark mode-3" id="shell"><div class="loading">Chargement de Corpodex…</div></main><script src="app.js" defer></script></body></html>')
