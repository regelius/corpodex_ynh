// @ts-nocheck
(() => {
    'use strict';
    const demo = { companies: [], contacts: [], offers: [], apps: [], events: [], tasks: [], docs: [], campaigns: [], archives: [] };
    const paths = { search: 'M21 21l-5-5 M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0', plus: 'M12 5v14 M5 12h14', arrow: 'M5 12h14 M13 6l6 6-6 6', back: 'M19 12H5 M11 6l-6 6 6 6', close: 'M6 6l12 12 M18 6L6 18', building: 'M3 21h18 M6 21V4h12v17 M9 8h1 M14 8h1 M9 12h1 M14 12h1 M9 16h1 M14 16h1', people: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2 M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8 M22 21v-2a4 4 0 0 0-3-4 M16 3a4 4 0 0 1 0 8', time: 'M12 22a10 10 0 1 1 0-20 10 10 0 0 1 0 20 M12 6v6l4 2', graph: 'M12 12L4 5 M12 12l8-7 M12 12l8 7 M12 12l-8 7 M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6 M4 3a2 2 0 1 0 0 4 2 2 0 0 0 0-4 M20 3a2 2 0 1 0 0 4 2 2 0 0 0 0-4 M4 17a2 2 0 1 0 0 4 2 2 0 0 0 0-4 M20 17a2 2 0 1 0 0 4 2 2 0 0 0 0-4', folder: 'M3 7V4h6l3 3h9v13H3z', calendar: 'M3 5h18v16H3z M7 2v6 M17 2v6 M3 11h18', mail: 'M3 5h18v14H3z M3 6l9 7 9-7', phone: 'M6 3l4 4-2 3a14 14 0 0 0 6 6l3-2 4 4-2 3C10 22 2 14 3 5z', brief: 'M3 7h18v14H3z M8 7V3h8v4 M3 13h18 M10 13v2h4v-2', note: 'M5 3h14v18H5z M8 8h8 M8 12h8 M8 16h5', edit: 'M4 20l5-1L21 7l-4-4L5 15z M14 6l4 4', check: 'M4 12l5 5L20 6', grid: 'M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z', minus: 'M5 12h14' };
    Object.assign(paths, { max: 'M4 4h16v16H4z', restore: 'M8 3h13v13h-4 M3 8h13v13H3z', sun: 'M12 2v3 M12 19v3 M2 12h3 M19 12h3 M4.9 4.9l2 2 M17.1 17.1l2 2 M19.1 4.9l-2 2 M6.9 17.1l-2 2 M12 7a5 5 0 1 0 0 10 5 5 0 0 0 0-10', moon: 'M20 15a9 9 0 0 1-11-11 9 9 0 1 0 11 11', layers: 'M12 3l9 5-9 5-9-5z M3 12l9 5 9-5 M3 16l9 5 9-5', menu: 'M4 6h16 M4 12h16 M4 18h16', split: 'M3 4h18v16H3z M10 4v16', three: 'M3 4h18v16H3z M9 4v16 M15 4v16', tile: 'M3 4h18v16H3z M10 4v16 M10 12h11', target: 'M12 2v4 M12 18v4 M2 12h4 M18 12h4 M12 5a7 7 0 1 0 0 14 7 7 0 0 0 0-14 M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6', move: 'M12 2v20 M2 12h20 M9 5l3-3 3 3 M9 19l3 3 3-3 M5 9l-3 3 3 3 M19 9l3 3-3 3', pin: 'M9 3h6 M10 3v7l-4 4h12l-4-4V3 M12 14v7', more: 'M5 12h.1 M12 12h.1 M19 12h.1', chevron: 'M9 5l7 7-7 7', info: 'M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20 M12 11v6 M12 7h.01', download: 'M12 3v12 M7 10l5 5 5-5 M4 16v5h16v-5', home: 'M3 10l9-7 9 7v11h-7v-7h-4v7H3z', group: 'M3 5h14v14H3z M7 2h14v14', star: 'M12 3l2.8 5.7 6.2.9-4.5 4.4 1 6.2-5.5-2.9-5.5 2.9 1-6.2-4.5-4.4 6.2-.9z', reset: 'M4 11a8 8 0 1 1 2 6 M4 4v7h7', bottom: 'M3 4h18v16H3z M3 13h18', eye: 'M2 12s4-7 10-7 10 7 10 7-4 7-10 7-10-7-10-7 M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6' });
    const modes = [
        { name: 'Minimaliste', line: 'Bureau libre, raccourcis et barre des tâches', detail: 'Le bureau de référence. Déplace, redimensionne, réduis et maximise indépendamment chaque fenêtre. Les raccourcis restent à gauche, les fenêtres ouvertes dans la barre du bas.', test: 'Fais glisser une fenêtre par son titre et redimensionne-la par le coin inférieur droit. Double-clique sur le titre pour maximiser.' },
        { name: 'Dock', line: 'Dock flottant et aperçu de toutes les fenêtres', detail: 'Navigation concentrée dans un dock flottant. Un clic sur une icône réactive le module, un deuxième clic sur le module actif le réduit. Le bouton Vue d’ensemble rassemble les fenêtres ouvertes dans une galerie.', test: 'Ouvre plusieurs contacts et entreprises, puis utilise Vue d’ensemble pour passer de l’une à l’autre.' },
        { name: 'Verre', line: 'Surfaces translucides et isolation du premier plan', detail: 'Un espace immersif, translucide, sans icônes de bureau permanentes. Le mode Concentration atténue les autres fenêtres sans les fermer.', test: 'Active Concentration, puis change de fenêtre par la barre des tâches. Bascule aussi entre verre clair et sombre.' },
        { name: 'Magnétique', line: 'Fenêtres jointives, trois dispositions et échange des zones', detail: 'Les fenêtres s’assemblent sans se recouvrir. Trois dispositions changent la répartition des zones. Les nouvelles fenêtres trouvent automatiquement une place.', test: 'Utilise les trois pictogrammes de disposition. Fais glisser le titre d’une fenêtre sur une autre pour échanger leurs places.' },
        { name: 'Espaces', line: 'Plusieurs bureaux indépendants, une seule base de données', detail: 'Trois bureaux de départ : Recherche d’emploi, Réseau et Veille. Chacun possède ses propres fenêtres, sans dupliquer les données. Un nouveau bureau peut être créé.', test: 'Change de bureau, ouvre une fenêtre, puis utilise le bouton Déplacer vers un espace sur son en-tête.' },
        { name: 'Orbital', line: 'Lanceur circulaire contextuel, sans menu permanent', detail: 'Le menu apparaît autour du point de clic, avec les modules organisés en orbite. Le bouton c. en bas à gauche offre également un accès au lanceur.', test: 'Fais un clic droit sur le fond du bureau ou clique sur c. Sélectionne un module sur le cercle.' },
        { name: 'Sans bordures', line: 'Feuilles de travail discrètes et regroupement par onglets', detail: 'Le cadre de la fenêtre s’efface au profit du contenu. Les commandes restent discrètes. Plusieurs fiches peuvent être réunies dans une seule fenêtre à onglets.', test: 'Ouvre deux fenêtres, puis clique sur Regrouper avec… dans l’en-tête de l’une. Passe ensuite d’un onglet à l’autre ou détache-le.' },
        { name: 'Adaptatif', line: 'Scène principale et fenêtres satellites réorganisées', detail: 'Une fenêtre principale occupe l’essentiel du bureau. Les autres restent visibles dans un rail secondaire. Promouvoir une fenêtre échange automatiquement les rôles.', test: 'Clique sur le titre d’une fenêtre satellite. Change la position du rail, à droite ou en bas, puis ouvre de nouvelles fiches.' }
    ];
    const modules = [['searchview', 'Recherche avancée', 'search'], ['campaigns', 'Campagnes', 'folder'], ['events', 'Échanges', 'note'], ['statistics', 'Statistiques', 'grid'], ['archives', 'Archives', 'folder'], ['settings', 'Paramètres', 'menu'], ['notifications', 'Notifications', 'mail'], ['companies', 'Entreprises', 'building'], ['contacts', 'Contacts', 'people'], ['offers', 'Annonces', 'brief'], ['apps', 'Candidatures', 'folder'], ['timeline', 'Chronos', 'time'], ['relations', 'Constellation', 'graph'], ['agenda', 'Agenda', 'calendar'], ['docs', 'Documents', 'note']];
    const kinds = { searchview: 'search', campaigns: 'folder', campaign: 'folder', events: 'note', statistics: 'grid', archives: 'folder', settings: 'menu', notifications: 'mail', companies: 'building', company: 'building', contacts: 'people', person: 'people', offers: 'brief', offer: 'brief', apps: 'folder', app: 'folder', timeline: 'time', event: 'note', relations: 'graph', agenda: 'calendar', task: 'calendar', docs: 'note', doc: 'note' };
    const collection = { campaign: 'campaigns', company: 'companies', person: 'contacts', offer: 'offers', app: 'apps', event: 'events', task: 'tasks', doc: 'docs' };
    const labels = { campaign: 'Campagne', company: 'Entreprise', person: 'Contact', offer: 'Annonce', app: 'Candidature', event: 'Échange', task: 'Relance', doc: 'Document' };
    const types = ['Courriel', 'Appel', 'Rencontre', 'Visioconférence', 'LinkedIn', 'Autre message', 'Entretien', 'Candidature', 'Document transmis', 'Événement professionnel', 'Note', 'Autre'];
    const statuses = ['Brouillon', 'Envoyée', "En cours d’étude".replace('’', "'"), 'Entretiens', 'Proposition reçue', 'Acceptée', 'Refusée par entreprise', 'Refusée par candidat', 'Retirée', 'Sans réponse'];
    const typeColors = { 'Courriel': '#4a90b9', 'Appel': '#419681', 'Entretien': '#ba8050', 'Candidature': '#8a72c1', 'Annonce': '#7587a2', 'Rencontre': '#d18a94', 'Note': '#9e9c87', 'Relance': '#bd9b42', 'LinkedIn': '#557cb4', 'Décision': '#aa696b' };
    let db = structuredClone(demo), mode = 3, serial = 1, z = 1, modal = null, overview = false, orbit = null, context = null, states = {}, toastTimer = null, closingWins = new Set(), lastActionRect = null, activeMotion = null;
    const $ = s => document.querySelector(s), esc = s => String(s ?? '').replace(/[&<>"']/g, x => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[x])), norm = s => String(s ?? '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase(), match = (o, q) => norm(JSON.stringify(o)).includes(norm(q)), get = (k, id) => db[k]?.find(o => o.id === id), co = id => get('companies', id), pe = id => get('contacts', id), companyName = id => co(id)?.name || 'Sans entreprise', person = p => p ? `${p.first} ${p.last}` : 'Contact', sortEvents = (es = db.events) => [...es].sort((a, b) => (b.date + (b.time || '')).localeCompare(a.date + (a.time || ''))), ce = id => sortEvents(db.events.filter(e => e.company === id)), cp = id => db.contacts.filter(p => p.companies.includes(id)), date = (d, opts = { day: 'numeric', month: 'short', year: 'numeric' }) => d ? (preferences.dateFormat === 'iso' ? String(d).slice(0, 10) : new Intl.DateTimeFormat(profileLocale(), { ...opts, timeZone: 'UTC' }).format(new Date(d + 'T12:00:00Z'))) : '—', short = d => date(d, { day: 'numeric', month: 'short' }), color = t => catalogColor('eventTypes', t, typeColors[t] || '#7b9b8b');
    const ico = n => `<svg class="ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${paths[n] || paths.note}"/></svg>`, typeIcon = t => catalogItems('eventTypes').find(x => x.name === t)?.icon || ({ Courriel: 'mail', Appel: 'phone', Entretien: 'people', Annonce: 'brief', Candidature: 'brief', Rencontre: 'people' }[t] || 'note'), btn = (t, a, i = '', cl = '') => `<button type="button" class="btn ${cl}" data-a="${esc(a)}" title="${esc(t)}">${i ? ico(i) : ''}<span class="txt">${esc(t)}</span></button>`, ib = (i, t, a, cl = '') => `<button type="button" class="iconbtn ${cl}" data-a="${esc(a)}" title="${esc(t)}" aria-label="${esc(t)}">${ico(i)}</button>`, empty = t => `<p class="empty">${esc(t)}</p>`, logo = c => `<span class="logo" style="--bg:${esc(c?.colors?.[0] || '#dce5dd')};--fg:${esc(c?.colors?.[1] || '#34584c')}">${esc(c?.logo || '?')}</span>`, avatar = p => `<span class="avatar">${esc((p?.first?.[0] || '') + (p?.last?.[0] || ''))}</span>`, openAction = (k, id = '') => `open:${k}:${id}`;
    const enLabels = { "Ouvrir": "Open", "Langue / Language": "Language", "Fenêtre": "Window", "Aide": "Help", "Thème": "Theme", "Premier plan": "Bring to front", "Mettre au premier plan": "Bring to front", "Maximiser / restaurer": "Maximize / restore", "Afficher bureau": "Show desktop", "Rétablir bureau": "Reset desktop", "Concentration": "Focus mode", "Chronos lié": "Linked Chronos", "Constellation liée": "Linked Constellation", "Recherche avancée": "Advanced search", "Campagnes": "Campaigns", "Campagne": "Campaign", "Échanges": "Interactions", "Échange": "Interaction", "Statistiques": "Statistics", "Archives": "Archives", "Paramètres": "Settings", "Notifications": "Notifications", "Entreprises": "Companies", "Entreprise": "Company", "Contacts": "Contacts", "Contact": "Contact", "Annonces": "Job postings", "Annonce": "Job posting", "Candidatures": "Applications", "Candidature": "Application", "Agenda": "Agenda", "Documents": "Documents", "Document": "Document", "Relance": "Follow-up", "Bureau": "Desktop", "Fenêtres": "Windows", "Mosaïque": "Tile windows", "Recherche globale": "Global search", "Recherche globale (Ctrl+K)": "Global search (Ctrl+K)", "Rechercher": "Search", "Rechercher…": "Search…", "Rechercher une entreprise…": "Search for a company…", "Nom, e-mail, téléphone…": "Name, email, phone…", "Rechercher dans les annonces…": "Search job postings…", "Rechercher une candidature…": "Search applications…", "Rechercher un document…": "Search documents…", "Entreprise, contact, annonce, mot dans une note…": "Company, contact, job posting, word in a note…", "Mode concentration": "Focus mode", "Désactiver la concentration": "Exit focus mode", "Changer de thème": "Switch theme", "Aide et commandes": "Help and shortcuts", "Déconnexion": "Sign out", "Créer": "Create", "Ajouter": "Add", "Modifier": "Edit", "Enregistrer": "Save", "Annuler": "Cancel", "Fermer": "Close", "Supprimer": "Delete", "Réduire": "Minimize", "Maximiser": "Maximize", "Restaurer": "Restore", "Vue d’ensemble": "Overview", "Afficher le bureau": "Show desktop", "Lanceur Orbital": "Orbital launcher", "Aucune fenêtre ouverte": "No open windows", "Toutes les fenêtres": "All windows", "Ouvrir un module": "Open a module", "Favoris du bureau": "Desktop favorites", "Retirer des favoris": "Remove from favorites", "Épingler au bureau": "Pin to desktop", "Désépingler": "Unpin", "Épingler": "Pin", "Tous les modules": "All modules", "Répertoire": "Directory", "Réglages": "Settings", "Créer un élément": "Create an item", "Réinitialiser le bureau": "Reset desktop", "Aucun résultat": "No results", "Aucun": "None", "Aucune": "None", "Tous": "All", "Toutes": "All", "Choisir": "Select", "Présentation": "View", "Liste": "List", "Cartes": "Cards", "Tableau": "Table", "Filtres et tri": "Filters and sorting", "Toutes étiquettes": "All tags", "Toutes entreprises": "All companies", "Toutes les entreprises": "All companies", "Tous statuts / catégories": "All statuses / categories", "Tous contrats": "All contracts", "Alphabétique": "Alphabetical", "Modification récente": "Recently modified", "Date métier": "Record date", "Nombre d’échanges": "Number of interactions", "Candidatures ouvertes": "Open applications", "Inclure les terminées": "Include completed", "Effacer les filtres": "Clear filters", "Nom / intitulé": "Name / title", "Contexte": "Context", "État": "State", "Étiquettes": "Tags", "Étiquette": "Tag", "Taille de page": "Page size", "Raison sociale": "Legal name", "Pays": "Country", "Nom commercial": "Trading name", "Forme juridique": "Legal form", "Secteur": "Industry", "Adresse": "Address", "Code postal": "Postal code", "Ville": "City", "Effectif": "Headcount", "Site internet": "Website", "Site web": "Website", "Page carrières": "Careers page", "Téléphone": "Phone", "Téléphones": "Phones", "E-mails": "Emails", "Activité": "Business activity", "Notes personnelles": "Personal notes", "Notes": "Notes", "Prénom": "First name", "Nom": "Last name", "Intitulé": "Title", "Publication": "Publication", "Date limite": "Deadline", "Référence": "Reference", "Contrat": "Contract", "Lieu": "Location", "Rémunération": "Compensation", "Minimum": "Minimum", "Maximum": "Maximum", "Devise": "Currency", "Télétravail": "Remote work", "Temps de travail": "Working hours", "URL d’origine": "Original URL", "Texte intégral": "Full text", "Date d’envoi": "Date sent", "Canal": "Channel", "Rémunération attendue": "Expected compensation", "Clôture": "Closed on", "Motif": "Reason", "Retour recruteur": "Recruiter feedback", "Proposition": "Offer", "Conditions": "Terms", "Titre": "Title", "Date": "Date", "Heure": "Time", "Compte rendu": "Meeting notes", "Action": "Action", "Échéance": "Due date", "Fin": "End", "Lien visioconférence": "Video call link", "Catégorie": "Category", "Description": "Description", "Début": "Start", "Couleur": "Color", "Entreprise actuelle": "Current company", "Contacts liés": "Linked contacts", "Annonce liée": "Linked job posting", "Candidature liée": "Linked application", "Contact référent": "Primary contact", "Intérêt": "Interest", "Version exacte de l’annonce": "Exact posting version", "Version actuelle": "Current version", "Type": "Type", "Statut": "Status", "Nature": "Type", "Sens": "Direction", "Priorité": "Priority", "Récurrence": "Recurrence", "Étiquette principale": "Primary tag", "Étiquettes complémentaires": "Additional tags", "Associations complémentaires": "Additional associations", "Entreprises associées": "Linked companies", "Annonces associées": "Linked postings", "Candidatures associées": "Linked applications", "Échanges associés": "Linked interactions", "Actions associées": "Linked actions", "Fiches associées": "Linked records", "Aucune association": "No associations", "(nouvelle version, facultatif)": "(new version, optional)", "Récupérer depuis l’URL": "Retrieve from URL", "Analyser le texte collé": "Analyze pasted text", "Enregistrement effectué": "Saved", "Aucune note": "No notes", "Aucun contact": "No contacts", "Aucune annonce": "No postings", "Aucune candidature": "No applications", "Aucun document": "No documents", "Aucune entreprise": "No companies", "Aucune action": "No actions", "Aucune archive": "No archived records", "Aucun fichier associé": "No linked file", "Fiche entreprise": "Company record", "Fiche contact": "Contact record", "Fiche": "Record", "Historique": "History", "Historique des échanges": "Interaction history", "Informations complémentaires": "Additional information", "Versions originales": "Original versions", "Révision": "Revision", "Aperçu": "Preview", "Versions du fichier": "File versions", "Télécharger l’original": "Download original", "Exporter la fiche": "Export record", "Archives et corbeille": "Archives and trash", "Supprimer définitivement": "Delete permanently", "Archivé": "Archived", "Corbeille": "Trash", "Clair / sombre": "Light / dark", "Bureau vide": "Empty desktop", "Diagnostic": "Diagnostics", "Journal": "Log", "Doublons": "Duplicates", "Sécurité": "Security", "Référentiels": "Reference lists", "Historiques privés": "Private histories", "Verrouiller": "Lock", "Reconstruire l’index": "Rebuild index", "Préférences serveur": "Server preferences", "Opacité": "Opacity", "Flou": "Blur", "Animations": "Animations", "Fuseau horaire IANA (vide = serveur)": "IANA time zone (blank = server)", "Seuil historique d’inactivité": "Historical inactivity threshold", "Données": "Data", "Exporter le ZIP non chiffré": "Export unencrypted ZIP", "Exporter avec mot de passe": "Export with password", "Restaurer une archive": "Restore an archive", "Sécurité du compte": "Account security", "Mot de passe Corpodex": "Corpodex password", "Codes de récupération": "Recovery codes", "Configurer le TOTP": "Set up TOTP", "Désactiver le TOTP": "Disable TOTP", "Code TOTP ou code de récupération": "TOTP or recovery code", "Révoquer": "Revoke", "Session actuelle": "Current session", "Autre session": "Other session", "Recherches récentes": "Recent searches", "Fiches récentes": "Recent records", "Effacer": "Clear", "Mémoriser les recherches utilisées": "Remember used searches", "Mémoriser les fiches consultées": "Remember viewed records", "Tous les liens": "All links", "Actuels": "Current", "Historiques": "Historical", "Interentreprises": "Company-to-company", "Radial": "Radial", "Organique": "Organic", "Structuré": "Structured", "Rechercher un nœud": "Find a node", "Réinitialiser les positions": "Reset positions", "Replier les contacts par entreprise": "Collapse contacts by company", "Groupe déployé": "Expanded group", "Tous repliés": "All collapsed", "Replier ce groupe": "Collapse this group", "Déployer ce groupe": "Expand this group", "Réseau global": "Global network", "Réseau contextuel": "Contextual network", "Recentrer": "Fit view", "Trait continu : rattachement actuel": "Solid line: current affiliation", "Pointillé : échange historique": "Dashed line: historical interaction", "Ocre : relation déclarée": "Ochre: declared relationship", "Échelle": "Scale", "Date repère": "Reference date", "Toutes origines": "All origins", "Interactions saisies": "Recorded interactions", "Événements automatiques": "Automatic events", "Jour": "Day", "Semaine": "Week", "Mois": "Month", "Trimestre": "Quarter", "Année": "Year", "Personnalisée": "Custom", "Précédent": "Previous", "Suivant": "Next", "Aujourd’hui": "Today", "Frise proportionnelle": "Proportional timeline", "Réinitialiser les filtres": "Reset filters", "Vue enregistrée supprimée": "Saved view deleted", "Vues enregistrées": "Saved views", "Enregistrer cette vue": "Save this view", "Nouvelle vue": "New view", "Édition visuelle": "Visual editing", "Syntaxe texte": "Text syntax", "Mise en forme": "Formatting", "Lien": "Link", "Texte": "Text", "Colonne 1": "Column 1", "Colonne 2": "Column 2", "Note trop volumineuse": "Note too large", "Synthèse": "Overview", "Filtres cumulables": "Combined filters", "Appliquer les filtres": "Apply filters", "Localisation exacte": "Exact location", "Statut candidature": "Application status", "Indicateurs descriptifs · aucune prédiction": "Descriptive indicators · no prediction", "Calcul des indicateurs…": "Calculating indicators…", "Données sources": "Source records", "Non calculable": "Not available", "Résultats": "Results", "Aucune donnée": "No data", "Délais en jours": "Delays in days", "Médiane": "Median", "Brouillon": "Draft", "Envoyée": "Sent", "En cours d'étude": "Under review", "Entretiens": "Interviews", "Proposition reçue": "Offer received", "Acceptée": "Accepted", "Refusée par entreprise": "Rejected by company", "Refusée par candidat": "Declined by applicant", "Retirée": "Withdrawn", "Sans réponse": "No response", "À faire": "To do", "En cours": "In progress", "Terminée": "Completed", "Annulée": "Cancelled", "Active": "Active", "Expirée": "Expired", "Inconnu": "Unknown", "À étudier": "To review", "Intéressante": "Interesting", "Prioritaire": "Priority", "Non retenue": "Not selected", "Réponse à une annonce": "Response to posting", "Spontanée": "Unsolicited application", "Sollicitation recruteur": "Recruiter outreach", "Entrant": "Incoming", "Sortant": "Outgoing", "Réciproque": "Two-way", "Préparation": "Preparation", "En pause": "Paused", "Abandonnée": "Abandoned", "À dates fixes": "Fixed dates", "Après achèvement": "After completion", "Entreprise introuvable": "Company not found", "Contact introuvable": "Contact not found", "Aucun événement correspondant": "No matching event", "Échange introuvable": "Interaction not found", "Aucun interlocuteur associé": "No linked participants", "Annonce introuvable": "Job posting not found", "Candidature introuvable": "Application not found", "Aucune relance": "No follow-ups", "Relance introuvable": "Follow-up not found", "Document introuvable": "Document not found", "Créer d’abord un autre espace": "Create another workspace first", "Ouvrir une deuxième fenêtre pour la regrouper": "Open a second window to group it", "Campagne introuvable": "Campaign not found", "Aucun rappel interne": "No internal reminders", "Aucune relation déclarée": "No declared relationships", "Aucune relation historique distincte": "No separate historical relationships", "Aucune transmission déclarée": "No declared transmissions", "Aucun doublon détecté": "No duplicates found", "Dates indisponibles": "Dates unavailable", "Aucun texte disponible": "No text available", "Aucune version": "No versions", "Aucune recherche enregistrée": "No saved searches", "Aucune commande applicative": "No application command", "Aucun libellé": "No labels", "Aucun intervalle connu": "No known interval", "Aucune fiche enregistrée": "No saved records", "Annonces archivées": "Archived job postings", "À venir": "Upcoming", "Fiche absorbée": "Merged record", "Candidater": "Apply", "Ouvrir la fiche": "Open record", "Ouvrir Orbital": "Open Orbital", "Retrouver les fenêtres": "Find windows", "Réinitialiser": "Reset", "Fiche conservée": "Retained record", "Annuler la fusion": "Undo merge", "Versions": "Versions", "Archiver": "Archive", "Fusionner": "Merge", "Consulter": "View", "Reporter 15 min": "Snooze 15 min", "Ajouter une relation": "Add relationship", "Retirer": "Remove", "Déclarer une transmission": "Record transmission", "Événement": "Event", "Occurrence précédente": "Previous occurrence", "Statistiques de la campagne": "Campaign statistics", "Actualiser": "Refresh", "Voir cette révision": "View revision", "Voir le document": "View document", "Enregistrer les critères": "Save criteria", "Enregistrer une nouvelle vue": "Save new view", "Actualiser cette vue": "Update this view", "Aucune fenêtre visible": "No visible windows", "Cascade : espace insuffisant pour la mosaïque": "Cascade: not enough space to tile windows", "Démonstration réinitialisée": "Demo reset", "Bureau réinitialisé (données conservées)": "Desktop reset (records retained)", "Fenêtres regroupées": "Windows grouped", "Compléter les champs obligatoires": "Complete required fields", "Choisir une annonce de la même entreprise": "Choose a posting from the same company", "Choisir une candidature de la même entreprise": "Choose an application from the same company", "Enregistrement simulé effectué": "Simulated save completed", "Le profil serveur a changé ailleurs : sa composition est restaurée.": "The server profile was changed elsewhere; its layout was restored.", "Fiche enregistrée ; brouillon serveur à vérifier.": "Record saved; check the server draft.", "Statut enregistré": "Status saved", "Index reconstruit": "Index rebuilt", "État enregistré": "State saved", "TOTP désactivé": "TOTP disabled", "Archive chiffrée téléchargée": "Encrypted archive downloaded", "Indique l’adresse de l’annonce": "Enter the posting URL", "Colle d’abord le texte intégral": "Paste the full text first", "Préremplissage local indicatif. Le texte intégral reste inchangé.": "Suggested local prefill. The full text is unchanged.", "Relation enregistrée": "Relationship saved", "Transmission historisée": "Transmission recorded", "Fusion enregistrée": "Merge saved", "Fusion annulée": "Merge undone", "Jalon réel enregistré": "Actual milestone recorded", "Action terminée": "Task completed", "Échéance modifiée": "Due date changed", "Notifications enregistrées": "Notification settings saved", "Archive de fiche générée": "Record archive generated", "Export généré": "Export generated", "Trop de critères sélectionnés": "Too many selected criteria", "Trop de critères": "Too many criteria", "Copié": "Copied", "Copie indisponible": "Copy unavailable", "Fiche supprimée": "Record deleted", "Nouvel espace créé": "New workspace created", "Zones échangées": "Areas swapped", "Vue enregistrée": "View saved", "Vue actualisée": "View updated", "20 fichiers maximum": "Maximum 20 files", "Import multiple": "Multiple file import", "Déposer des fichiers ici": "Drop files here", "Fichier requis": "File required", "Campagne active": "Active campaign", "Sans campagne": "No campaign", "Ouvrir la campagne": "Open campaign", "Quitter le contexte": "Exit context", "Utiliser ce contexte": "Use this context", "Tableau de bord": "Dashboard", "Dossier sans catégorie": "Uncategorized folder", "Import documentaire": "Document import", "Fichiers": "Files", "Mio par fichier": "MiB per file", "Importer": "Import", "Fichiers importés": "Imported files", "Configurer les widgets": "Configure widgets", "Réponse humaine": "Human response", "Événements de gestion": "Management events", "Déplacer": "Move", "Aucun widget": "No widgets", "Déplacer à gauche": "Move left", "Déplacer à droite": "Move right", "Largeur": "Width", "Hauteur": "Height", "Ajouter un widget": "Add a widget", "Système": "System", "Devise par défaut": "Default currency", "Occupation du stockage": "Storage usage", "Apparence": "Appearance", "Conserver les fiches et les fichiers": "Keep records and files", "Préférences": "Preferences", "Personnalisation": "Customization", "Maintenance": "Maintenance", "Réinitialisations sélectives": "Selective resets", "Tous les paramètres": "All settings", "Espace disponible": "Available space", "Cette archive ZIP contient des données personnelles non chiffrées. Continuer ?": "This ZIP contains unencrypted personal data. Continue?", "Reconstruire l’index de recherche ?": "Rebuild the search index?", "Placer cet élément dans la corbeille ?": "Move this item to the trash?", "Révoquer cette session ?": "Revoke this session?", "Récupérer la page publique et préremplir les champs disponibles ? Les champs non vides concernés seront remplacés.": "Retrieve the public page and prefill available fields? Existing affected values will be replaced.", "Fusionner les fiches et transférer leurs dépendances ?": "Merge records and transfer dependencies?", "Retirer cette relation déclarée ?": "Remove this declared relationship?", "Annuler cette fusion si aucune dépendance nouvelle ne s’y oppose ?": "Undo this merge if no new dependency prevents it?", "Créer une nouvelle version à partir de celle-ci ?": "Create a new version from this one?", "Le fichier exporté contient des informations privées non chiffrées. Continuer ?": "The exported file contains unencrypted private information. Continue?", "Supprimer ces critères enregistrés ?": "Delete these saved criteria?", "Fusionner ces étiquettes dans les fiches actuelles ?": "Merge these tags in current records?", "Reprendre ce brouillon sur la version actuelle ? Vérifie les différences avant validation.": "Resume this draft on the current revision? Review the differences before saving.", "Remplacer les saisies actuelles par le brouillon ?": "Replace current input with the draft?", "Remplacer les réglages enregistrés de cette vue ?": "Replace this view's saved settings?", "Supprimer cette vue sans modifier les données ?": "Delete this view without changing records?", "Effacer cet historique uniquement ?": "Clear only this history?", "Configurer la double authentification": "Configure two-factor authentication", "Confirmer le TOTP": "Confirm TOTP", "Exporter une archive chiffrée": "Export encrypted archive", "Restaurer une archive Corpodex": "Restore a Corpodex archive", "Déclarer une relation interentreprises": "Declare a company relationship", "Fusionner deux fiches": "Merge two records", "Doublons potentiels": "Potential duplicates", "Événements regroupés": "Grouped events", "Terminer l’action": "Complete task", "Versions documentaires": "Document versions", "Enregistrer une recherche": "Save a search", "Fusion des étiquettes": "Merge tags", "Suppression définitive": "Permanent deletion", "Versions et comparaison": "Versions and comparison", "Enregistrer la vue": "Save view", "Tous types": "All types", "Défile horizontalement pour parcourir les événements.": "Scroll horizontally to browse events.", "Interlocuteurs": "Participants", "Annonce associée": "Linked posting", "Candidature associée": "Linked application", "Chronos de la candidature": "Application Chronos", "Aucun fichier réel stocké dans ce prototype.": "No actual file stored in this prototype.", "Cliquer · zoomer · déplacer": "Click · zoom · move", "Sélectionne un nœud pour accéder à sa fiche.": "Select a node to open its record.", "↗ Détacher": "↗ Detach", "Votre espace professionnel": "Your professional workspace", "Les liens restent.": "Connections endure.", "Un bureau pour retrouver les entreprises, les personnes et l’histoire de vos échanges.": "A desktop for your companies, people and interaction history.", "Clic droit ou lanceur Orbital en bas à gauche pour naviguer.": "Right-click or use the Orbital launcher at the bottom left to navigate.", "Fenêtres satellites · cliquer sur un titre": "Satellite windows · click a title", "Cliquez pour reprendre la consultation.": "Click to resume viewing.", "Réduite": "Minimized", "ESPACE PROFESSIONNEL": "PROFESSIONAL WORKSPACE", "Simulation de document texte : aucun fichier n’est téléversé.": "Text document simulation: no file is uploaded.", "À essayer": "Try this", "Commandes communes": "Common shortcuts", "Ctrl / Cmd + K : recherche globale": "Ctrl / Cmd + K: global search", "Échap : fermer un menu ou un dialogue": "Esc: close a menu or dialog", "Double-clic sur un titre : maximiser / restaurer": "Double-click a title: maximize / restore", "Clic droit : menu Orbital contextuel, en bas à gauche": "Right-click: contextual Orbital menu, bottom left", "Sur mobile : une seule fenêtre au premier plan.": "On mobile: one window in the foreground.", "Créer l’espace": "Create workspace", "Les fiches seront réunies dans une fenêtre à onglets.": "Records will be grouped in a tabbed window.", "Toutes les données de démonstration et la disposition du bureau seront réinitialisées.": "Demo data and desktop layout will be reset.", "Du": "From", "Au": "To", "À défaut d’heure, échéance à 9 h dans le fuseau du profil.": "Without a time, due at 9 AM in the profile's time zone.", "Extraction indicative, à vérifier avant enregistrement.": "Suggested extraction; check before saving.", "Le contexte principal est conservé. Un document peut être lié à plusieurs fiches de chaque type.": "The main context is retained. A document can link to several records of each type.", "Fiche absorbée, conservée pour l’historique.": "Merged record retained for history.", "Candidatures par statut": "Applications by status", "Actions arrivées à échéance": "Due tasks", "Versions enregistrées": "Saved versions", "Prépare ton application d’authentification. Aucun service externe ne sera appelé.": "Prepare your authenticator app. No external service will be contacted.", "Générer le secret": "Generate secret", "Code à six chiffres": "Six-digit code", "Activer": "Enable", "J’ai conservé les codes": "I have saved the codes", "Cette opération invalide les autres sessions et les codes de récupération.": "This invalidates other sessions and recovery codes.", "Désactiver": "Disable", "Mot de passe de l’archive": "Archive password", "Confirmer": "Confirm", "Générer et télécharger": "Generate and download", "Archive ZIP ou CDX": "ZIP or CDX archive", "Vérifier et restaurer": "Verify and restore", "Relations interentreprises": "Company relationships", "Entreprises liées par des échanges historiques": "Companies linked by past interactions", "Documents effectivement transmis": "Documents actually transmitted", "Original transmis": "Transmitted original", "Entreprise cible": "Target company", "Nature de la relation": "Relationship type", "Inverser le sens": "Reverse direction", "Choisir un document": "Choose a document", "Date réelle de transmission": "Actual transmission date", "Déclarer": "Record", "Chargement…": "Loading…", "Fiche à absorber": "Record to merge", "Confirmer la fusion": "Confirm merge", "Choisir la valeur": "Choose value", "Rapprochements indicatifs, jamais fusionnés automatiquement.": "Suggestions only; never merged automatically.", "Comparer": "Compare", "Affichage limité aux 160 premiers nœuds : utiliser une vue contextuelle pour explorer les autres.": "Showing the first 160 nodes; use a contextual view to explore others.", "Sélectionner un nœud pour consulter les liens et leur origine.": "Select a node to inspect links and their sources.", "Recherche": "Search", "Exclues": "Excluded", "Incluses": "Included", "Non renseigné": "Not specified", "Montants numériques uniquement pour les bornes comparables.": "Numeric amounts only for comparable ranges.", "Objectifs numériques facultatifs": "Optional numerical targets", "Jalons confirmés": "Confirmed milestones", "Ces jalons sont distincts des changements de statut automatiques.": "These milestones are separate from automatic status changes.", "Échanges et historique de l’action": "Interactions and task history", "Objectifs": "Targets", "Enregistrer le jalon": "Save milestone", "La prochaine occurrence sera créée si elle n’existe pas déjà.": "The next occurrence will be created if it does not already exist.", "Consigner un échange réellement intervenu": "Record an interaction that actually occurred", "Action indépendante : aucun échange professionnel ne sera inventé.": "Independent task: no professional interaction will be invented.", "Confirmer l’achèvement": "Confirm completion", "Glisse une action sur une autre date pour la reprogrammer.": "Drag a task to another date to reschedule it.", "Inclure les archives": "Include archives", "Mesure": "Metric", "Moyenne": "Mean", "Comparaisons": "Comparisons", "Rémunérations comparables": "Comparable compensation", "Source / unité": "Source / unit", "Médiane borne basse": "Median lower bound", "Médiane borne haute": "Median upper bound", "Groupe": "Group", "Envois": "Submissions", "Réponses": "Replies", "Propositions": "Offers", "Canaux": "Channels", "Les rappels internes restent disponibles.": "Internal reminders remain available.", "Autorisation navigateur": "Browser permission", "E-mail via la messagerie locale": "Email through local mail service", "Adresse de destination": "Destination address", "Tranquillité": "Quiet hours", "Différer les signaux externes": "Defer external notifications", "De": "From", "Télécharger cette version": "Download this version", "Télécharger": "Download", "Texte ou phrase exacte entre guillemets": "Text or exact phrase in quotes", "Tri": "Sort", "Recherche en cours…": "Searching…", "Version historique en lecture seule": "Read-only historical version", "Seuls les critères sont conservés, pas les résultats.": "Only criteria are saved, not the results.", "Référentiel": "Reference list", "Configurer": "Configure", "Nouveau libellé / libellé à personnaliser": "New label / label to customize", "Icône": "Icon", "Fusionner des étiquettes": "Merge tags", "Étiquette à remplacer": "Tag to replace", "Étiquette conservée": "Retained tag", "Chargement du brouillon…": "Loading draft…", "Reprendre": "Resume", "Écarter": "Discard", "Copier": "Copy", "Recopier le code": "Copy the code", "Version précédente": "Previous version", "Version comparée": "Compared version", "Aucune différence.": "No differences.", "Mini-navigation": "Mini navigation", "Afficher": "Show", "Masquer": "Hide", "Intervalles historiques d’inactivité": "Historical inactivity intervals", "100 intervalles les plus récents affichés.": "Showing the 100 most recent intervals.", "Documents liés": "Linked documents", "Facultatifs et distincts. Aucune saisie au clavier ni navigation en arrière-plan n’est enregistrée.": "Optional and separate. Keystrokes and background navigation are not recorded.", "Effacer les recherches": "Clear searches", "Consultations récentes": "Recently viewed", "Effacer les consultations": "Clear recently viewed", "Aperçu du document": "Document preview", "Page": "Page", "Zoom": "Zoom", "Ajuster": "Fit", "Texte extrait": "Extracted text", "Rendu en cours…": "Rendering…", "Page indisponible, fin du document ou isolation inactive.": "Page unavailable, end of document or isolation inactive.", "Extraction en attente. Actualise dans quelques instants.": "Extraction pending. Refresh shortly.", "Aperçu textuel indisponible pour ce format.": "Text preview unavailable for this format.", "Extraction impossible ; le fichier original reste disponible.": "Extraction failed; the original file is still available.", "Texte tronqué à la limite de sécurité.": "Text truncated at the safety limit.", "Texte extrait localement.": "Text extracted locally.", "État inconnu": "Unknown state", "Ouvrir cette catégorie": "Open this category", "Page courante": "Current page", "Arborescence": "Folder tree", "Actif": "Active", "En préparation": "In preparation", "Inconnue": "Unknown", "Document Word": "Word document", "Classeur Excel": "Excel workbook", "Présentation PowerPoint": "PowerPoint presentation", "Aperçu structuré en lecture seule, sans mise en page originale.": "Read-only structural preview, without original layout.", "Aperçu limité": "Limited preview", "Feuille": "Sheet", "Diapositive": "Slide", "Valeur mémorisée, formule non exécutée": "Cached value, formula not executed", "Valeurs mémorisées ; aucune formule ni conversion de format numérique exécutée.": "Cached values; formulas and number-format conversions are not executed.", "Aperçu Office indisponible ; télécharger l’original ou consulter le texte extrait.": "Office preview unavailable; download the original or view the extracted text.", "Annuler la mise en forme": "Undo formatting", "Rétablir la mise en forme": "Redo formatting", "Nœuds non repliés": "Uncollapsed nodes", "Liens affichés": "Displayed links", "Les liens hors page restent consultables depuis chaque nœud.": "Off-page links remain available from each node.", "Relations du nœud": "Node relationships", "Hors page": "Off page", "Centrer": "Center", "Limite de positions personnalisées atteinte.": "Custom position limit reached.", "Étiquettes (plusieurs par fiche)": "Tags (multiple per record)", "Relations déclarées actuelles": "Current declared relationships", "Premier échange sur la période": "First interaction in the period", "Dernier échange sur la période": "Last interaction in the period", "Éléments correspondant à l’indicateur": "Records matching the metric", "Évolution cumulée": "Cumulative evolution", "Fiches sélectionnées par date métier ou de création ; ce graphique ne reconstitue pas les états historiques.": "Selected records by business or creation date; this graph does not reconstruct historical states.", "Cumul": "Cumulative", "Sans date exploitable": "Without usable date", "Autres pages de base": "Other database pages", "Pages libres ou hors objets": "Free or non-object pages", "Secteurs": "Sectors", "Villes": "Cities", "Formes juridiques": "Legal forms", "Effectifs": "Headcount", "Rattachements": "Affiliations", "Échanges sur la période": "Interactions in the period", "Nombre d’échanges sur la période": "Number of interactions in the period", "100 éléments maximum.": "Maximum 100 items.", "50 premiers résultats affichés.": "Showing the first 50 results.", "Action source": "Source task", "Action à effectuer": "Task to complete", "Ajouter une coordonnée": "Add contact detail", "Anomalies documentaires": "Document issues", "Appliquer à mon formulaire": "Apply to my form", "Aucun champ incompatible.": "No conflicting fields.", "Campagnes associées": "Linked campaigns", "Candidatures avec entretien": "Applications with an interview", "Candidatures avec proposition": "Applications with an offer", "Candidatures envoyées": "Submitted applications", "Compte propriétaire": "Owner account", "Conflit de révision": "Revision conflict", "Conflit indépendant de la révision : vérifier les dépendances.": "Conflict unrelated to revision: check dependencies.", "Conservation du journal": "Journal retention", "Conversion indisponible": "Conversion unavailable", "Créer un espace": "Create workspace", "Dans ton application d’authentification, crée un compte Corpodex avec la clé ci-dessous (SHA-1, 6 chiffres, 30 secondes).": "Create a Corpodex entry in your authenticator app using the key below (SHA-1, 6 digits, 30 seconds).", "Date de l’échange": "Interaction date", "Date de publication ou collecte": "Publication or collection date", "Date de version": "Release date", "Date réelle": "Actual date", "Date réelle de fin (facultative)": "Actual end date (optional)", "Date réelle d’achèvement": "Actual completion date", "Densité": "Density", "Dernier résultat connu, non actualisé.": "Last known result, not refreshed.", "Diagnostic automatique": "Automatic integrity check", "Entreprises associées (Ctrl/cmd pour plusieurs)": "Linked companies (Ctrl/Cmd for multiple)", "Fond": "Background", "Format des dates": "Date format", "Formulaire actualisé. Vérifie puis enregistre.": "Form updated. Review and save.", "Identifiant de fiche": "Record ID", "Image de fond locale": "Local background image", "Image de fond trop volumineuse": "Background image too large", "Image non prise en charge (8 Mio maximum).": "Unsupported image (8 MiB maximum).", "Indicateurs descriptifs — données enregistrées": "Descriptive indicators — recorded data", "Interlocuteurs (sélection multiple)": "Participants (multiple selection)", "Intitulé du poste": "Job title", "JPEG optimisé, synchronisé avec le profil serveur (96 Kio maximum).": "Optimized JPEG, synchronized with server profile (96 KiB maximum).", "La fiche a été modifiée ailleurs. Les modifications indépendantes sont réunies ; choisis chaque valeur incompatible. Aucun enregistrement automatique.": "This record was edited elsewhere. Independent changes are combined; choose a value for each conflict. Nothing is saved automatically.", "La fiche n’est plus active. Aucune modification appliquée.": "The record is no longer active. No changes were applied.", "Lancer un diagnostic": "Run integrity check", "Le diagnostic planifié vérifie la base et les originaux sans bloquer les écritures métier. Un résultat devenu obsolète est ignoré.": "Scheduled integrity checks inspect the database and originals without blocking business writes. Outdated results are discarded.", "Les versions originales restent accessibles.": "Original versions remain available.", "Localisation": "Location", "Ma saisie": "My input", "Mémoriser par défaut": "Save as default", "Nature de l’échange": "Interaction type", "Nom de l’espace": "Workspace name", "Nom du document fictif": "Sample document name", "Nouvelle modification serveur : relance la comparaison.": "A further server change occurred: run the comparison again.", "Premier jour de la semaine": "First day of week", "Rappel (minutes avant échéance ; vide = aucun)": "Reminder (minutes before due date; blank = none)", "Rappels internes persistants": "Persistent internal reminders", "Recherche transversale · critères enregistrables": "Cross-record search · saveable criteria", "Restaurer la sélection": "Restore selection", "Retirer l’image": "Remove image", "Supprimer automatiquement les anciennes entrées du journal technique ? Les versions métier seront conservées.": "Automatically delete old technical journal entries? Business record versions will be retained.", "Supprimer la ligne": "Remove row", "Supprimer la vue": "Delete view", "Sélectionner": "Select", "Sélectionner la page": "Select page", "Toutes les N unités (1 à 365)": "Every N units (1 to 365)", "Une relation a changé. Rouvre la fiche avant de résoudre le conflit.": "A relationship changed. Reopen the record before resolving the conflict.", "Version initiale": "Initial version", "Version serveur": "Server version", "Vider la sélection": "Clear selection", "Zoom arrière": "Zoom out", "Zoom avant": "Zoom in", "sélectionnés": "selected", "Diagnostic en cours": "Diagnostic running", "Diagnostic terminé": "Diagnostic completed", "Résultat obsolète": "Outdated result", "Diagnostic impossible": "Diagnostic unavailable", "Anomalie critique détectée": "Critical issue detected", "Aucune anomalie critique détectée": "No critical issue detected", "Clés étrangères invalides": "Invalid foreign keys", "Liens incohérents": "Inconsistent links", "Références de fichiers invalides": "Invalid file references", "Fiches métier manquantes": "Missing business records", "Types incohérents": "Inconsistent types", "Index manquants": "Missing index entries", "Index superflus": "Extra index entries", "Révisions courantes absentes": "Missing current revisions", "Originaux contrôlés": "Originals checked", "Quotidien": "Daily", "Hebdomadaire": "Weekly", "Mensuel": "Monthly", "Illimitée": "Unlimited", "30 jours": "30 days", "90 jours": "90 days", "1 an": "1 year", "2 ans": "2 years", "Onglet initial": "Initial tab", "Mini-frise": "Mini timeline", "Inactivité historique": "Historical inactivity", "Disposition": "Layout", "Profondeur": "Depth", "Regroupement": "Grouping", "Relations": "Relationships", "Sans limite de profondeur": "Unlimited depth", "Éléments": "Items", "Fiches": "Records", "Détail": "Detail", "create": "Created", "update": "Updated", "active": "Restored", "archived": "Archived", "trash": "Moved to trash", "integrity_checked": "Integrity checked", "csrf_refused": "CSRF denied", "login": "Signed in", "logout": "Signed out", "invalid_hash": "Invalid hash", "inconsistent_size": "Inconsistent size", "missing_or_changed": "Missing or changed", "missing_or_corrupt": "Missing or corrupt", "orphan": "Unreferenced original", "Chronos général": "Global Chronos", "Chronos de l’entreprise": "Company Chronos", "Toutes les interactions": "All interactions", "Toutes les actions": "All tasks", "Événements manuels": "Manual events", "Échanges identifiés": "Identified interactions", "Événements manuels dans le temps": "Manual events over time", "Natures des événements manuels": "Manual event types", "Gestion automatique": "Automatic management", "Envoyées datées": "Dated submissions", "Envoi non daté / incertain": "Undated or uncertain submission", "Brouillons jamais envoyés": "Unsubmitted drafts", "Session expirée": "Session expired", "Erreur serveur": "Server error", "authentification requise": "Authentication required", "session expirée": "Session expired", "CSRF refusé": "CSRF denied", "mode de protection : écritures suspendues": "Protection mode: writes suspended", "diagnostic déjà en cours": "Diagnostic already running", "sélection de restauration invalide": "Invalid restore selection", "action invalide": "Invalid action", "identifiant invalide": "Invalid ID", "date invalide": "Invalid date", "période invalide": "Invalid period", "curseur invalide": "Invalid cursor", "preference de presentation invalide": "Invalid display preference" };
    function tr(text) { return preferences?.language === 'en' ? (Object.hasOwn(enLabels, text) ? enLabels[text] : text) : text; }
    function make(kind, target = '', pos = [12, 10, 48, 76]) { return { id: 'w' + serial++, kind, target, x: pos[0], y: pos[1], w: pos[2], h: pos[3], z: ++z, min: false, max: false, tab: 'history', filter: '', scope: '', type: '', chrono: 'vertical', zoom: 1, panX: 0, panY: 0, selected: '', group: [], activeGroup: '', scroll: 0 }; }
    function makeSpace(name, wins) { return { id: 's' + serial++, name, windows: wins, front: wins.at(-1)?.id || '' }; }
    function initial(n) { let a = makeSpace('Bureau', []); return { spaces: [a], space: a.id, dark: true, layout: 0, focus: false, railBottom: false, showDesktop: false, visited: false, pins: [] }; }
    states[3] = initial(3);
    const st = () => states[mode], space = () => st().spaces.find(s => s.id === st().space), wins = () => space().windows, findWin = id => wins().find(w => w.id === id), front = () => findWin(space().front), visible = () => wins().filter(w => !w.min), actual = w => w.group.find(g => g.id === w.activeGroup) || w;
    function v5Title(w) { let k = w.kind, o = get(collection[k], w.target); if (k === 'company')
        return o?.name || tr('Entreprise'); if (k === 'person')
        return person(o); if (['offer', 'app', 'event', 'task'].includes(k))
        return o?.title || tr(labels[k]); if (k === 'doc')
        return o?.name || tr('Document'); if (k === 'timeline')
        return 'Chronos' + (w.target ? ' · ' + companyName(w.target) : ''); if (k === 'relations')
        return 'Constellation' + (w.target ? ' · ' + companyName(w.target) : ''); return tr(modules.find(m => m[0] === k)?.[1] || k); }
    function winTitle(w) { return title(actual(w)); }
    function selectFront(w) { if (!w)
        return; w.min = false; w.z = ++z; space().front = w.id; st().showDesktop = false; syncHeaderWindows(); }
    function fixFront() { if (!front() || front().min) {
        space().front = visible().sort((a, b) => b.z - a.z)[0]?.id || '';
    } }
    function rectLike(r) { return r ? { left: r.left, top: r.top, width: r.width, height: r.height } : null; }
    function getRect(sel) { let el = typeof sel === 'string' ? $(sel) : sel; if (!el || !el.getBoundingClientRect)
        return null; let r = el.getBoundingClientRect(); return r.width > 0 && r.height > 0 ? rectLike(r) : null; }
    function windowNode(id) { return document.querySelector('.window[data-win="' + CSS.escape(id) + '"]'); }
    function launchRect() { return getRect('.topbar [data-a="orbit"]') || getRect('.topbar [data-a="overview"]') || getRect('.brand') || { left: 16, top: 8, width: 42, height: 34 }; }
    function moduleForWindow(kind) { return ({ company: 'companies', person: 'contacts', offer: 'offers', app: 'apps', doc: 'docs', event: 'events', task: 'agenda', campaign: 'campaigns' })[kind] || kind; }
    function headerRect(kind) { return getRect('.topbar [data-a="module:' + CSS.escape(moduleForWindow(kind)) + '"]') || getRect('.topbar [data-a="overview"]') || getRect('.topbar .brand') || getRect('.topbar'); }
    function syncHeaderWindows() {
        const all = wins();
        document.querySelectorAll('.topbar button[data-a^="module:"],.topbar button[data-a="overview"],.topbar button[data-a="campaign-context"]').forEach(el => {
            const a = el.dataset.a, key = a === 'campaign-context' ? 'campaigns' : a.slice(7), matched = a === 'overview' ? all : all.filter(w => moduleForWindow(actual(w).kind) === key);
            const state = matched.some(w => !w.min && !st().showDesktop && w.id === space().front) ? 'front' : matched.some(w => !w.min && !st().showDesktop) ? 'open' : matched.length ? 'minimized' : '';
            if (!el.dataset.baseLabel)
                el.dataset.baseLabel = el.getAttribute('aria-label') || el.title;
            const label = el.dataset.baseLabel, count = preferences.language === 'en' ? (matched.length === 1 ? '1 open window' : matched.length + ' open windows') : (matched.length === 1 ? '1 fenêtre ouverte' : matched.length + ' fenêtres ouvertes');
            if (state) {
                el.dataset.windowState = state;
                el.dataset.openCount = String(matched.length);
                el.setAttribute('aria-label', label + ' — ' + count);
                el.title = label + ' — ' + count;
            }
            else {
                delete el.dataset.windowState;
                delete el.dataset.openCount;
                el.setAttribute('aria-label', label);
                el.title = label;
            }
        });
    }
    function taskRect(id) { const w = findWin(id); return (w ? headerRect(actual(w).kind) : null) || getRect('.topbar [data-a="overview"]') || launchRect(); }
    function cancelMotion() { if (!activeMotion)
        return; let m = activeMotion; activeMotion = null; cancelAnimationFrame(m.raf); m.layer.remove(); m.live?.classList.remove('motion-hidden'); }
    function captureWindow(el) { if (!el)
        return null; let rect = getRect(el); if (!rect)
        return null; return { rect, source: el.cloneNode(true), scroll: el.querySelector('.winbody')?.scrollTop || 0, hscroll: el.querySelector('.horizon')?.scrollLeft || 0 }; }
    // A small strip mesh makes the actual window contents bend toward the launch point.
    // All application state is updated before motion begins; cancelling motion is harmless.
    function flyWindow(snap, target, incoming = false, live = null) {
        if (preferences.animations === false || !snap || !target || matchMedia('(prefers-reduced-motion: reduce)').matches)
            return;
        cancelMotion();
        let full = snap.rect;
        if (full.width < 1 || full.height < 1)
            return;
        let layer = document.createElement('div');
        layer.className = 'motion-layer';
        layer.setAttribute('aria-hidden', 'true');
        layer.inert = true;
        layer.style.setProperty('--motion-fill', st().dark ? 'rgba(26,48,53,.96)' : 'rgba(226,244,235,.96)');
        $('#shell').appendChild(layer);
        let m = { layer, live, raf: 0 };
        activeMotion = m;
        try {
            let count = 14, parts = [], h = full.height / count;
            for (let i = 0; i < count; i++) {
                let part = document.createElement('div');
                part.className = 'motion-slice';
                let clone = snap.source.cloneNode(true);
                clone.classList.add('motion-copy');
                clone.classList.remove('motion-hidden', 'closing', 'opening', 'dimmed');
                clone.removeAttribute('data-win');
                clone.removeAttribute('aria-label');
                clone.querySelectorAll('[id]').forEach(x => x.removeAttribute('id'));
                clone.querySelectorAll('[data-a]').forEach(x => x.removeAttribute('data-a'));
                Object.assign(part.style, { width: full.width + 'px', height: (h + (i === count - 1 ? 0 : .7)) + 'px' });
                Object.assign(clone.style, { width: full.width + 'px', height: full.height + 'px', top: (-h * i) + 'px', left: '0px', zIndex: '0' });
                part.appendChild(clone);
                layer.appendChild(part);
                if (clone.querySelector('.winbody'))
                    clone.querySelector('.winbody').scrollTop = snap.scroll;
                if (clone.querySelector('.horizon'))
                    clone.querySelector('.horizon').scrollLeft = snap.hscroll;
                parts.push(part);
            }
            if (live)
                live.classList.add('motion-hidden');
            let start = performance.now(), duration = preferences.animationMs || 420;
            let clamp = x => Math.max(0, Math.min(1, x)), smooth = x => { x = clamp(x); return x * x * (3 - 2 * x); }, mix = (a, b, t) => a + (b - a) * t;
            function paint(now) { if (activeMotion !== m)
                return; let t = clamp((now - start) / duration), p = incoming ? 1 - t : t, vertical = smooth(p); let towardBottom = target.top + target.height / 2 >= full.top + full.height / 2; let top = mix(full.top, target.top, vertical), height = mix(full.height, target.height, vertical); let edge = v => { let near = towardBottom ? v : 1 - v, bend = smooth((p - .27 * (1 - near)) / .73); return { x: mix(full.left, target.left, bend), w: Math.max(1, mix(full.width, target.width, bend)), y: top + height * v }; }; parts.forEach((part, i) => { let a = edge(i / count), b = edge((i + 1) / count), q = a.w / b.w, g = q - 1; /* project each strip as a trapezoid, with edges shared by its neighbors */ /* project each strip as a trapezoid, with edges shared by its neighbors */ part.style.transform = `matrix3d(${a.w / full.width},0,0,0,${(b.x * q - a.x) / h},${(b.y * q - a.y) / h},0,${g / h},0,0,1,0,${a.x},${a.y},0,1)`; }); layer.style.opacity = String(1 - .20 * smooth((p - .65) / .35)); if (t < 1)
                m.raf = requestAnimationFrame(paint);
            else
                cancelMotion(); }
            paint(start);
            m.raf = requestAnimationFrame(paint);
        }
        catch (err) {
            cancelMotion();
            console.warn('Animation désactivée :', err);
        }
    }
    function flyIn(w, from) { let live = windowNode(w.id), snap = captureWindow(live); flyWindow(snap, from, true, live); }
    function restoreWin(w) { if (!w)
        return; let needs = w.min || st().showDesktop || !getRect(windowNode(w.id)), from = taskRect(w.id); selectFront(w); overview = false; orbit = null; context = null; render(); if (needs)
        flyIn(w, from); }
    function openWin(kind, target = '', opts = {}) { recordConsultation(kind, target); cancelMotion(); let w = wins().find(w => [w, ...w.group].some(g => g.kind === kind && g.target === target)), fresh = !w, needs = fresh || w?.min || st().showDesktop || !getRect(windowNode(w?.id || '')); let origin = fresh ? headerRect(kind) : taskRect(w.id); if (w) {
        let g = [w, ...w.group].find(g => g.kind === kind && g.target === target);
        w.activeGroup = g === w ? '' : g.id;
    }
    else {
        let n = wins().length, sz = ['settings', 'statistics', 'campaign'].includes(kind) ? [66, 83] : kind === 'company' || kind === 'relations' || kind === 'timeline' || kind === 'searchview' ? [52, 85] : ['person', 'event', 'task', 'offer', 'app'].includes(kind) ? [42, 72] : [37, 81], x = Math.min(100 - sz[0] - 2, 8 + (n % 5) * 8), y = Math.min(100 - sz[1] - 2, 4 + (n % 4) * 6);
        w = make(kind, target, [x, y, sz[0], sz[1]]);
        Object.assign(w, preferences.moduleDefaults?.[kind] || {});
        if (kind === 'timeline' && w.chronoScale && w.chronoScale !== 'all')
            chronoNavigate(w, 'anchor');
        wins().push(w);
    } selectFront(w); if (opts.tab)
        actual(w).tab = opts.tab; if (opts.scope)
        actual(w).scope = opts.scope; overview = false; orbit = null; context = null; modal = null; render(); if (needs)
        flyIn(w, origin); lastActionRect = null; return w; }
    function closeWin(id) { let w = findWin(id); if (!w)
        return; cancelMotion(); let snap = captureWindow(windowNode(id)), to = headerRect(actual(w).kind); space().windows = wins().filter(x => x.id !== id); fixFront(); render(); flyWindow(snap, to); }
    function minWin(id) { let w = findWin(id); if (!w || w.min)
        return; cancelMotion(); let snap = captureWindow(windowNode(id)), to = taskRect(id); w.min = true; fixFront(); render(); flyWindow(snap, to); }
    function toggleMax(id) { let w = findWin(id); if (!w)
        return; cancelMotion(); let from = getRect(windowNode(id)); w.max = !w.max; selectFront(w); render(); let el = windowNode(id), to = getRect(el); if (preferences.animations !== false && from && to && el?.animate && !matchMedia('(prefers-reduced-motion: reduce)').matches) {
        el.animate([{ transformOrigin: '0 0', transform: `translate(${from.left - to.left}px,${from.top - to.top}px) scale(${from.width / to.width},${from.height / to.height})` }, { transformOrigin: '0 0', transform: 'none' }], { duration: preferences.animationMs || 250, easing: 'cubic-bezier(.2,.8,.2,1)' });
    } }
    function toggleTask(id) { let w = findWin(id); if (!w)
        return; if (w.id === space().front && !w.min && !st().showDesktop)
        minWin(id);
    else
        restoreWin(w); }
    function openModule(k) { let w = wins().find(w => w.kind === k && !w.target); if (mode === 2 && w && space().front === w.id && !w.min && !st().showDesktop)
        minWin(w.id);
    else
        openWin(k); }
    function rememberScroll() { document.querySelectorAll('.window[data-win]').forEach(el => { let w = findWin(el.dataset.win); if (w) {
        let body = el.querySelector('.winbody');
        if (body)
            actual(w).scroll = body.scrollTop;
        let h = el.querySelector('.horizon,.chronoscroll');
        if (h)
            actual(w).scrollX = h.scrollLeft;
    } }); }
    const entity = (kind, id, main, sub, lead, tail = '') => `<button class="entity" data-a="${openAction(kind, id)}">${lead}<span class="grow"><strong>${esc(main)}</strong><small>${esc(sub)}</small></span>${tail ? `<span class="tail">${esc(tail)}</span>` : ico('chevron')}</button>`, companyRow = c => entity('company', c.id, c.name, c.sector + ' · ' + c.city, logo(c), ce(c.id).length + ' échanges'), personRow = p => entity('person', p.id, person(p), p.companies.map(companyName).join(' · ') || 'Sans entreprise', avatar(p)), offerRow = o => entity('offer', o.id, o.title, companyName(o.company) + ' · ' + o.contract + ' · ' + short(o.date), ico('brief')), appRow = a => entity('app', a.id, a.title, companyName(a.company) + ' · ' + a.status, ico('folder')), docRow = d => entity('doc', d.id, d.name, companyName(d.company) + ' · ' + short(d.date), ico('note'));
    function header(t, sub = '', actions = '') { return `<div class="section-head"><div class="grow"><h2>${esc(t)}</h2>${sub ? `<small>${esc(sub)}</small>` : ''}</div>${actions}</div>`; }
    function searchField(w, placeholder) { return `<input class="filter" data-filter="${w.id}" value="${esc(w.filter)}" placeholder="${esc(placeholder)}" aria-label="${esc(placeholder)}">`; }
    function v5ListContents(w) { let { kind, filter } = w; let defs = { companies: [db.companies, companyRow, 'Entreprises', 'entreprises', 'company', 'Rechercher une entreprise…'], contacts: [db.contacts, personRow, 'Contacts', 'contacts', 'person', 'Nom, e-mail, téléphone…'], offers: [db.offers, offerRow, 'Annonces', 'annonces', 'offer', 'Rechercher dans les annonces…'], apps: [db.apps, appRow, 'Candidatures', 'candidatures', 'app', 'Rechercher une candidature…'], docs: [db.docs, docRow, 'Documents', 'documents', 'doc', 'Rechercher un document…'] }; let [arr, fn, t, unit, formKind, placeholder] = defs[kind]; let filtered = arr.filter(x => match(x, filter) || match(companyName(x.company), filter) || (x.companies || []).some(c => match(companyName(c), filter))); return `${header(t, `${arr.length} ${unit}`, btn(tr('Ajouter'), 'form:' + formKind, 'plus', 'primary'))}${searchField(w, placeholder)}<div class="listrows" data-list="${w.id}" style="margin-top:8px">${filtered.map(fn).join('') || empty(tr('Aucun résultat'))}</div>`; }
    function companyContent(w) {
        let c = co(w.target);
        if (!c)
            return empty(tr('Entreprise introuvable'));
        let contacts = cp(c.id), events = ce(c.id), offers = db.offers.filter(o => o.company === c.id), apps = db.apps.filter(o => o.company === c.id), docs = db.docs.filter(o => o.company === c.id || o.companies?.includes(c.id));
        let tabs = [['history', 'Chronos', events.length], ['identity', 'Fiche', ''], ['contacts', 'Contacts', contacts.length], ['offers', 'Annonces', offers.length], ['apps', 'Candidatures', apps.length], ['docs', 'Documents', docs.length]];
        let body = '';
        switch (w.tab) {
            case 'identity':
                body = `<dl class="detailgrid"><dt>${tr("Secteur")}</dt><dd>${esc(c.sector || '—')}</dd><dt>${tr("Ville")}</dt><dd>${esc(c.city || '—')}</dd><dt>SIREN</dt><dd>${esc(c.siren || '—')}</dd><dt>${tr("Site web")}</dt><dd>${esc(c.site || '—')}</dd><dt>${tr("Catégorie")}</dt><dd>${esc(c.tag || '—')}</dd></dl><div class="rule"></div><h3>Notes</h3><div class="pre notes" style="margin-top:10px">${richNote(c.notes || 'Aucune note')}</div>`;
                break;
            case 'contacts':
                body = header(tr('Contacts liés'), '', btn(tr('Ajouter'), 'form:person::' + c.id, 'plus')) + (contacts.map(personRow).join('') || empty(tr('Aucun contact')));
                break;
            case 'offers':
                body = header(tr('Annonces archivées'), '', btn(tr('Ajouter'), 'form:offer::' + c.id, 'plus')) + (offers.map(offerRow).join('') || empty(tr('Aucune annonce')));
                break;
            case 'apps':
                body = header(tr('Candidatures'), '', btn(tr('Ajouter'), 'form:app::' + c.id, 'plus')) + (apps.map(appRow).join('') || empty(tr('Aucune candidature')));
                break;
            case 'docs':
                body = header('Documents', '', btn(tr('Ajouter'), 'form:doc::' + c.id, 'plus')) + (docs.map(docRow).join('') || empty(tr('Aucun document')));
                break;
            default: body = businessChronos(w, events, false);
        }
        return `<div class="company-head">${logo(c)}<div class="grow"><div class="eyebrow">${tr("Fiche entreprise")}</div><h1>${esc(c.name)}</h1><div class="meta">${esc([c.sector, c.city, c.tag].filter(Boolean).join(' · '))}</div></div></div><div class="row wrap">${btn(tr('Échange'), 'form:event::' + c.id, 'plus', 'primary')}${btn(tr('Modifier'), 'form:company:' + c.id, 'edit')}${btn('Constellation', 'open:relations:' + c.id, 'graph')}${btn('Chronos', 'open:timeline:' + c.id, 'time')}${ib('star', isPinned('company', c.id) ? tr('Retirer des favoris') : tr('Épingler au bureau'), 'pin:company:' + c.id, isPinned('company', c.id) ? 'active' : '')}</div><div class="tabs">${tabs.map(([k, t, n]) => `<button class="${w.tab === k ? 'active' : ''}" data-a="tab:${w.id}:${k}">${t}${n !== '' ? `<span class="tabnum">${n}</span>` : ''}</button>`).join('')}</div>${body}`;
    }
    function personContent(w) { let p = pe(w.target); if (!p)
        return empty(tr('Contact introuvable')); let events = sortEvents(db.events.filter(e => e.contacts.includes(p.id))); return `<div class="company-head">${avatar(p)}<div class="grow"><div class="eyebrow">${tr("Fiche contact")}</div><h1>${esc(person(p))}</h1><div class="meta">${esc(p.companies.map(companyName).join(' · '))}</div></div></div><div class="row wrap">${btn(tr('Modifier'), 'form:person:' + p.id, 'edit')}${btn(tr('Échange'), 'form:event::' + (p.companies[0] || '') + ':' + p.id, 'plus', 'primary')}${ib('star', isPinned('person', p.id) ? tr('Retirer des favoris') : tr('Épingler au bureau'), 'pin:person:' + p.id, isPinned('person', p.id) ? 'active' : '')}</div><div class="rule"></div><dl class="detailgrid"><dt>${tr("Téléphones")}</dt><dd>${contactValues(p.phones, 'tel', p.phoneLabels)}</dd><dt>${tr("E-mails")}</dt><dd>${contactValues(p.emails, 'mail', p.emailLabels)}</dd><dt>LinkedIn</dt><dd>${esc(p.linkedin || '—')}</dd><dt>Notes</dt><dd class="pre">${richNote(p.notes || '—')}</dd></dl><div class="rule"></div><h3>${tr("Entreprises associées")}</h3>${p.companies.map(id => co(id) ? companyRow(co(id)) : '').join('') || empty(tr('Aucune entreprise'))}<div class="rule"></div><h3>${tr("Historique des échanges")}</h3>${businessChronos(w, events, false)}`; }
    function v5ChronoContent(w, events, global) { let all = events.filter(e => (!w.type || e.type === w.type) && (!w.scope || e.company === w.scope) && match(e, w.filter)), toolbar = `<div class="filters"><span class="eyebrow grow">${all.length} interaction${all.length === 1 ? '' : 's'}</span>${global && !w.target ? `<select data-change="scope:${w.id}" aria-label="Filtrer par entreprise"><option value="">${tr("Toutes les entreprises")}</option>${db.companies.map(c => `<option value="${c.id}" ${w.scope === c.id ? 'selected' : ''}>${esc(c.name)}</option>`).join('')}</select>` : ''}<select data-change="type:${w.id}" aria-label="Type d’événement"><option value="">${tr("Tous types")}</option>${types.map(t => `<option ${w.type === t ? 'selected' : ''}>${esc(t)}</option>`).join('')}</select>${btn(w.chrono === 'vertical' ? 'Frise →' : 'Liste ↓', 'chrono:' + w.id, 'time')}</div>`; if (!all.length)
        return toolbar + empty(tr('Aucun événement correspondant')); if (w.chrono === 'horizontal')
        return toolbar + `<div class="horizon">${[...all].reverse().map(e => `<div class="h-item" style="--event:${color(e.type)}"><div class="h-date">${date(e.date)}</div><span class="dot"></span><button data-a="${openAction('event', e.id)}"><small>${esc(e.type)}</small><b>${esc(e.title)}</b><p>${esc(global ? companyName(e.company) : e.notes)}</p></button></div>`).join('')}</div><p class="hint">${tr("Défile horizontalement pour parcourir les événements.")}</p>`; return toolbar + `<div class="timeline">${all.map(e => `<div class="time-row" style="--event:${color(e.type)}"><div class="time-date">${short(e.date)}<small>${esc(e.time || '')}</small></div><div class="time-rail"><span class="time-dot"></span></div><button class="time-card" data-a="${openAction('event', e.id)}"><span class="event-kind">${esc(e.type)}</span><b>${esc(e.title)}</b><p>${esc(e.notes)}</p><small>${esc([global ? companyName(e.company) : '', ...e.contacts.map(id => person(pe(id)))].filter(Boolean).join(' · '))}</small></button></div>`).join('')}</div>`; }
    function eventContent(w) { let e = get('events', w.target); if (!e)
        return empty(tr('Échange introuvable')); return `<div class="eyebrow" style="color:${color(e.type)}">${esc(e.type)} · ${date(e.date)} ${esc(e.time)}</div><h1 style="margin:8px 0 12px">${esc(e.title)}</h1><div class="row wrap">${btn(tr('Modifier'), 'form:event:' + e.id, 'edit')}${btn(tr('Entreprise'), 'open:company:' + e.company, 'building')}</div><div class="rule"></div><div class="pre">${richNote(e.notes || 'Aucune note')}</div><div class="rule"></div><h3>${tr("Interlocuteurs")}</h3>${e.contacts.map(id => pe(id) ? personRow(pe(id)) : '').join('') || empty(tr('Aucun interlocuteur associé'))}${e.offer && get('offers', e.offer) ? `<div class="rule"></div><h3>${tr("Annonce associée")}</h3>${offerRow(get('offers', e.offer))}` : ''}${e.app && get('apps', e.app) ? `<h3>${tr("Candidature associée")}</h3>${appRow(get('apps', e.app))}` : ''}`; }
    function offerContent(w) { let o = get('offers', w.target); if (!o)
        return empty(tr('Annonce introuvable')); return `<div class="eyebrow">Annonce archivée · ${date(o.date)}</div><h1 style="margin:8px 0 12px">${esc(o.title)}</h1><p class="muted">${esc(companyName(o.company))} · ${esc(o.contract)} · ${esc(o.location)}</p><div class="row wrap" style="margin:12px 0">${btn(tr('Modifier'), 'form:offer:' + o.id, 'edit')}${btn(tr('Candidater'), 'form:app::' + o.company + '::' + o.id, 'plus', 'primary')}${btn(tr('Entreprise'), 'open:company:' + o.company, 'building')}</div><dl class="detailgrid"><dt>${tr("Rémunération")}</dt><dd>${esc(o.salary || '—')}</dd><dt>Source</dt><dd>${esc(o.url || '—')}</dd></dl><div class="rule"></div><h3>${tr("Texte intégral")}</h3><div class="pre" style="margin-top:12px">${richNote(o.text || '')}</div>`; }
    function appContent(w) { let a = get('apps', w.target); if (!a)
        return empty(tr('Candidature introuvable')); return `<div class="eyebrow">Candidature · ${date(a.date)}</div><h1 style="margin:8px 0 12px">${esc(a.title)}</h1><p class="muted">${esc(companyName(a.company))}</p><div class="row wrap" style="margin:12px 0">${btn(tr('Modifier'), 'form:app:' + a.id, 'edit')}${btn(tr('Entreprise'), 'open:company:' + a.company, 'building')}<select class="status" data-change="status:${a.id}" aria-label="Statut de la candidature">${statuses.map(s => `<option value="${esc(s)}" ${s === a.status ? 'selected' : ''}>${esc(tr(s))}</option>`).join('')}</select></div><div class="notes pre">${richNote(a.notes || 'Aucune note')}</div>${a.offer && get('offers', a.offer) ? offerRow(get('offers', a.offer)) : ''}<div class="rule"></div><h3>${tr("Chronos de la candidature")}</h3>${businessChronos(w, sortEvents(db.events.filter(e => e.app === a.id)), false)}`; }
    function taskRows(tasks) { return tasks.map(t => `<div class="task"><button class="check ${t.done ? 'done' : ''}" data-a="tasktoggle:${t.id}" title="${t.done ? 'Marquer à faire' : 'Terminer'}" aria-label="${t.done ? 'Marquer à faire' : 'Terminer'}">${t.done ? ico('check') : ''}</button><button class="grow" style="text-align:left;padding:0;${t.done ? 'opacity:.6' : ''}" data-a="${openAction('task', t.id)}"><b style="${t.done ? 'text-decoration:line-through' : ''}">${esc(t.title)}</b><small>${esc(companyName(t.company))} · ${date(t.date)}</small><p>${esc(t.notes)}</p></button></div>`).join('') || empty(tr('Aucune relance')); }
    function taskContent(w) { let t = get('tasks', w.target); if (!t)
        return empty(tr('Relance introuvable')); return `<div class="eyebrow">Relance · ${date(t.date)}</div><h1 style="margin:8px 0 12px">${esc(t.title)}</h1><div class="row wrap">${btn(t.done ? 'Rouvrir' : 'Terminer', 'tasktoggle:' + t.id, 'check', 'primary')}${btn(tr('Modifier'), 'form:task:' + t.id, 'edit')}${btn(tr('Entreprise'), 'open:company:' + t.company, 'building')}</div><div class="rule"></div><div class="pre">${esc(t.notes || '')}</div>`; }
    function v5DocContent(w) { let d = get('docs', w.target); return d ? `<div class="eyebrow">Document de démonstration · ${date(d.date)}</div><h1 style="margin:8px 0 12px">${esc(d.name)}</h1><p class="muted">${esc(companyName(d.company))}</p><div class="rule"></div><div class="pre">${esc(d.content)}</div><div class="rule"></div><p class="hint">${tr("Aucun fichier réel stocké dans ce prototype.")}</p>` : empty(tr('Document introuvable')); }
    function graphContent(w) { let scope = w.target, companies = scope ? [co(scope)].filter(Boolean) : db.companies, people = scope ? cp(scope) : db.contacts, ns = [], links = [], cx = 300, cy = 190; function n(id, k, label, x, y, r) { ns.push({ id, k, label, x, y, r }); } ; if (scope && companies.length) {
        n(scope, 'company', companies[0].name, cx, cy, 34);
        people.forEach((p, i) => { let a = -Math.PI / 2 + 2 * Math.PI * i / Math.max(people.length, 1); n(p.id, 'person', person(p), cx + 175 * Math.cos(a), cy + 121 * Math.sin(a), 20); links.push([scope, p.id]); });
    }
    else {
        companies.forEach((c, i) => { let a = -Math.PI / 2 + 2 * Math.PI * i / Math.max(companies.length, 1); n(c.id, 'company', c.name, cx + 160 * Math.cos(a), cy + 107 * Math.sin(a), 22); });
        people.forEach((p, i) => { let a = -Math.PI / 2 + 2 * Math.PI * i / Math.max(people.length, 1) + .15; n(p.id, 'person', person(p), cx + 253 * Math.cos(a), cy + 165 * Math.sin(a), 14); p.companies.forEach(id => links.push([id, p.id])); });
    } let nodes = new Map(ns.map(n => [n.id, n])); let sel = nodes.get(w.selected); let zoom = w.zoom || 1; return `<div class="section-head"><div><h2>Constellation</h2><small>${scope ? esc(companyName(scope)) : 'Entreprises et contacts'} · ${links.length} liens</small></div><div class="row">${ib('minus', tr('Zoom arrière'), 'gzoom:' + w.id + ':-1')}${ib('plus', tr('Zoom avant'), 'gzoom:' + w.id + ':1')}${ib('target', tr('Recentrer'), 'greset:' + w.id)}</div></div>${scope ? btn(tr('Réseau global'), 'open:relations:', 'graph') : ''}<div class="graphbox" data-graph="${w.id}" style="margin-top:10px"><svg viewBox="0 0 600 380" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Liens entre entreprises et contacts"><g data-graph-transform="${w.id}" transform="translate(${w.panX || 0} ${w.panY || 0}) translate(300 190) scale(${zoom}) translate(-300 -190)">${links.map(([a, b]) => { let x = nodes.get(a), y = nodes.get(b); return x && y ? `<line x1="${x.x}" y1="${x.y}" x2="${y.x}" y2="${y.y}" stroke="var(--muted)" opacity=".55" stroke-width="1.3"/>` : ''; }).join('')}${ns.map(n => { let isC = n.k === 'company'; return `<g role="button" tabindex="0" aria-label="${esc(n.label)}" data-a="gselect:${w.id}:${n.id}" transform="translate(${n.x} ${n.y})"><circle r="${n.r}" fill="${isC ? 'var(--accent)' : '#b4a1cf'}" stroke="${w.selected === n.id ? 'var(--ink)' : 'var(--paper)'}" stroke-width="${w.selected === n.id ? 3 : 2}"/><text text-anchor="middle" y="4" font-size="${isC ? 12 : 10}" font-weight="650" fill="${isC ? 'var(--accent-ink)' : '#29203b'}">${esc(isC ? co(n.id)?.logo : (pe(n.id)?.first?.[0] || '') + (pe(n.id)?.last?.[0] || ''))}</text><text text-anchor="middle" y="${n.r + 13}" font-size="${scope ? 11 : 9}" fill="var(--ink)">${esc(n.label.length > 23 ? n.label.slice(0, 21) + '…' : n.label)}</text></g>`; }).join('')}</g></svg></div><div class="graphlegend"><span><i style="background:var(--accent)"></i>${tr("Entreprise")}</span><span><i style="background:#b4a1cf"></i>Contact</span><span>${tr("Cliquer · zoomer · déplacer")}</span></div>${sel ? `<div class="graphselected row"><div class="grow"><h3>${esc(sel.label)}</h3><small>${sel.k === 'company' ? 'Entreprise' : 'Contact'}</small></div>${btn(tr('Ouvrir la fiche'), openAction(sel.k, sel.id), 'arrow', 'primary')}</div>` : '<p class="hint">Sélectionne un nœud pour accéder à sa fiche.</p>'}`; }
    function v5Body(w) { switch (w.kind) {
        case 'companies':
        case 'contacts':
        case 'offers':
        case 'apps':
        case 'docs': return listContents(w);
        case 'company': return companyContent(w);
        case 'person': return personContent(w);
        case 'event': return eventContent(w);
        case 'offer': return offerContent(w);
        case 'app': return appContent(w);
        case 'task': return taskContent(w);
        case 'doc': return docContent(w);
        case 'agenda': return header(tr('À venir'), db.tasks.filter(t => !t.done).length + ' actions en attente', btn(tr('Ajouter'), 'form:task', 'plus', 'primary')) + taskRows([...db.tasks].sort((a, b) => Number(a.done) - Number(b.done) || a.date.localeCompare(b.date)));
        case 'timeline': return header(w.target ? tr('Chronos de l’entreprise') : tr('Chronos général'), w.target ? companyName(w.target) : tr('Toutes les interactions'), btn(tr('Échange'), 'form:event::' + w.target, 'plus', 'primary')) + businessChronos(w, w.target ? ce(w.target) : sortEvents(), true);
        case 'relations': return graphContent(w);
        default: return empty(tr('Fenêtre'));
    } }
    function control(i, t, a, cl = '') { return `<button class="${cl}" title="${esc(t)}" aria-label="${esc(t)}" data-a="${esc(a)}">${ico(i)}</button>`; }
    function winHTML(w, rail = false) { let a = actual(w), cls = ['window', w.id === space().front ? 'front mobile-front' : '', w.max ? 'maxed' : '', mode === 3 && st().focus && w.id !== space().front ? 'dimmed' : ''].join(' '); let x = w.max ? 0 : w.x, y = w.max ? 0 : w.y, ww = w.max ? 100 : w.w, hh = w.max ? 100 : w.h; return `<section class="${cls}" data-win="${w.id}" data-kind="${a.kind}" style="left:${x}%;top:${y}%;width:${ww}%;height:${hh}%;z-index:${w.max && w.id === space().front ? 1500 : Math.min(w.z, 1400)}" aria-label="Fenêtre ${esc(winTitle(w))}"><header class="winbar" data-drag="${w.id}">${ico(kinds[a.kind] || 'note').replace('class="ico"', 'class="ico winicon"')}<span class="title">${esc(winTitle(w))}</span><div class="wincontrols">${control('more', 'Actions contextuelles', 'win-orbit:' + w.id)}${mode === 5 ? control('layers', 'Déplacer vers un espace', 'move-space:' + w.id) : ''}${mode === 7 ? control('group', 'Regrouper avec…', 'group:' + w.id) : ''}${mode === 8 && rail ? control('target', 'Promouvoir dans la scène principale', 'focus:' + w.id) : ''}${control('minus', 'Réduire', 'min:' + w.id)}${control(w.max ? 'restore' : 'max', w.max ? 'Restaurer' : 'Maximiser', 'max:' + w.id, 'maxbtn')}${control('close', 'Fermer', 'close:' + w.id, 'close')}</div></header>${mode === 7 && w.group.length ? `<div class="group-tabs">${[w, ...w.group].map(g => `<button class="${a === g ? 'active' : ''}" data-a="group-tab:${w.id}:${g.id}">${esc(title(g))}</button>`).join('')}${a !== w ? `<button data-a="detach:${w.id}:${a.id}" title="Détacher cet onglet">${tr("↗ Détacher")}</button>` : ''}</div>` : ''}<div class="winbody" data-body="${a.id}">${body(a)}</div>${![4, 8].includes(mode) ? `<div class="resize-handle" data-resize="${w.id}" title="Redimensionner"></div>` : ''}</section>`; }
    function shortcuts() { return `<div class="desk-shortcuts">${modules.slice(0, 7).map(([k, t, i]) => `<button class="desk-shortcut" data-a="module:${k}" title="Ouvrir ${t}"><span class="symbol">${ico(i)}</span>${t}</button>`).join('')}</div>`; }
    function dock() { let ww = wins(); return `<div class="dock-wrap"><div class="floating-dock">${ib('grid', tr('Vue d’ensemble'), 'overview')}${modules.map(([k, t, i]) => `<button class="dock-icon ${ww.some(w => w.kind === k) ? 'on' : ''} ${front()?.kind === k && !st().showDesktop ? 'hot' : ''}" title="${esc(t)}" aria-label="${esc(t)}" data-a="module:${k}">${ico(i)}</button>`).join('')}<span class="dock-sep"></span>${ww.filter(w => !modules.some(m => m[0] === w.kind)).map(w => `<button class="dock-icon on ${front()?.id === w.id ? 'hot' : ''}" title="${esc(winTitle(w))}" data-a="task:${w.id}" aria-label="${esc(winTitle(w))}">${ico(kinds[actual(w).kind] || 'note')}</button>`).join('')}${ib('home', tr('Afficher le bureau'), 'desktop')}</div></div>`; }
    function spaceTabs() { return `<div class="spaces">${st().spaces.map(s => `<button class="space-tab ${s.id === st().space ? 'active' : ''}" data-a="space:${s.id}"><span class="mini-screen">${s.windows.slice(0, 4).map((w, i) => `<i style="left:${8 + i * 12}%;top:${12 + i * 9}%;width:${44 + i * 4}%;height:${55 + i * 3}%"></i>`).join('')}</span><span>${esc(s.name)}<small>${s.windows.length} fenêtre${s.windows.length > 1 ? 's' : ''}</small></span></button>`).join('')}${ib('plus', tr('Créer un espace'), 'new-space')}</div>`; }
    function toolbar() { let shortcut = (i, t, a, cl = 'module-link') => `<button class="btn ${cl}" data-a="${a}" title="${esc(tr(t))}" aria-label="${esc(tr(t))}">${ico(i)}<span class="head-label">${esc(tr(t))}</span></button>`; return `<header class="topbar"><button class="brand" data-a="desktop" title="${tr("Afficher le bureau")}"><span class="mark">${brandMark()}</span>corpodex<span class="brand-dot">.</span></button><div class="module-strip">${shortcut('target', 'Orbital', 'orbit', 'orbit-top')}${shortcut('building', 'Entreprises', 'module:companies')}${shortcut('people', 'Contacts', 'module:contacts')}${shortcut('time', 'Chronos', 'module:timeline')}${shortcut('graph', 'Constellation', 'module:relations')}<span class="desk-sep"></span>${shortcut('home', 'Bureau', 'desktop', 'desktop-tools')}${shortcut('grid', 'Fenêtres', 'overview', 'desktop-tools window-overview')}${shortcut('tile', 'Mosaïque', 'arrange:tile', 'desktop-tools')}</div><span class="spacer"></span>${campaignHeader()}<button class="head-search" data-a="search" title="${tr("Recherche globale (Ctrl+K)")}" aria-label="${tr("Recherche globale")}">${ico('search')}<span>${tr("Rechercher")}</span><kbd>Ctrl K</kbd></button><div class="head-tools">${ib('eye', st().focus ? tr('Désactiver la concentration') : tr('Mode concentration'), 'concentration', st().focus ? 'active focus-btn' : 'focus-btn')}${ib(st().dark ? 'sun' : 'moon', tr('Changer de thème'), 'theme')}${ib('mail', 'Notifications', 'module:notifications')}${ib('menu', tr('Paramètres'), 'module:settings')}${ib('info', tr('Aide et commandes'), 'help')}${ib('close', tr('Déconnexion'), 'logout')}${btn(tr('Créer'), 'create', 'plus', 'primary')}</div></header>`; }
    function layerHTML() { let v = st().showDesktop ? [] : visible(); if (!v.length)
        return `<div class="desktop-empty"><div class="desktop-emblem">${brandMark()}</div><div class="row wrap" style="justify-content:center">${btn(tr('Ouvrir Orbital'), 'orbit', 'target', 'primary')}${btn(tr('Retrouver les fenêtres'), 'overview', 'grid')}</div></div>`; if (mode === 8) {
        let f = front();
        if (!f || f.min)
            f = v[0];
        let other = v.filter(w => w.id !== f.id);
        return `<div class="window-layer ${st().railBottom ? 'rail-bottom' : ''} ${other.length === 0 ? 'single' : ''}" id="layer"><div class="stage">${winHTML(f)}</div><div class="rail">${other.length ? '<div class="rail-label">Fenêtres satellites · cliquer sur un titre</div>' : ''}${other.map(w => winHTML(w, true)).join('')}</div></div>`;
    } let count = v.length === 1 ? 'count-1' : v.length === 2 ? 'count-2' : v.length > 3 ? 'count-many' : ''; return `<div class="window-layer layout-${st().layout} ${count}" id="layer">${v.map(w => winHTML(w)).join('')}</div>`; }
    function previewSummary(w) { let a = actual(w); if (a.kind === 'company') {
        let c = co(a.target);
        return `<div class="company-head">${logo(c)}<div><h3>${esc(c?.name)}</h3><small>${esc(c?.sector)} · ${ce(a.target).length} échanges</small></div></div><p class="hint">${esc(c?.notes || '')}</p>`;
    } if (a.kind === 'companies')
        return db.companies.slice(0, 3).map(c => `<div class="row" style="margin-bottom:6px">${logo(c)}<span>${esc(c.name)}</span></div>`).join(''); if (a.kind === 'person') {
        let p = pe(a.target);
        return `<div class="row">${avatar(p)}<div><b>${esc(person(p))}</b><br><small>${esc(p?.companies?.map(companyName).join(' · '))}</small></div></div>`;
    } if (a.kind === 'agenda')
        return db.tasks.filter(t => !t.done).slice(0, 3).map(t => `<div class="row" style="padding:5px 0">${ico('calendar')}<span>${esc(t.title)}<br><small>${short(t.date)}</small></span></div>`).join(''); if (a.kind === 'timeline')
        return sortEvents(a.target ? ce(a.target) : db.events).slice(0, 3).map(e => `<div class="row" style="padding:5px 0"><span class="pill">${short(e.date)}</span><b>${esc(e.title)}</b></div>`).join(''); return `<div class="row">${ico(kinds[a.kind])}<h3>${esc(title(a))}</h3></div><p class="hint" style="margin-top:10px">${tr("Cliquez pour reprendre la consultation.")}</p>`; }
    function overviewHTML() { return `<div class="overview"><div class="overview-head"><div><div class="eyebrow">${esc(space().name)}</div><h1>${tr("Toutes les fenêtres")}</h1></div>${btn(tr('Fermer'), 'overview', 'close')}</div><div class="overview-grid">${wins().map(w => `<button class="preview" data-a="focus:${w.id}"><span class="preview-title">${ico(kinds[actual(w).kind])}<span class="grow clip">${esc(winTitle(w))}</span>${w.min ? '<small>' + esc(preferences.language === 'en' ? 'Minimized' : 'Réduite') + '</small>' : ''}</span><span class="preview-content">${previewSummary(w)}</span></button>`).join('') || empty(tr('Aucune fenêtre ouverte'))}</div><div class="row" style="justify-content:center;margin-top:20px">${btn(tr('Ouvrir un module'), 'module-menu', 'plus', 'primary')}</div></div>`; }
    function brandMark() { return `<svg viewBox="0 0 32 32" fill="none" aria-hidden="true"><path d="M22 5.7a12 12 0 1 0 0 20.6M25.6 9a9.5 9.5 0 0 1 0 14M17.3 10.1a6.1 6.1 0 1 0 0 11.8M16 16h13" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"/><circle cx="29" cy="16" r="2" fill="currentColor"/></svg>`; }
    function isPinned(k, id) { return st().pins.some(p => p.k === k && p.id === id); }
    function desktopPins() { if (!st().showDesktop && visible().length)
        return ''; let items = st().pins.map(p => { let obj = p.k === 'searchview' ? savedSearches().find(x => x.id === p.id) : ['timeline', 'relations'].includes(p.k) ? namedViews().find(x => x.id === p.id && x.kind === p.k) : get(collection[p.k], p.id); return obj ? `<button data-a="${openAction(p.k, p.id)}" title="${esc(title({ kind: p.k, target: p.id }))}"><span class="pin-symbol">${ico(kinds[p.k])}<i></i></span><span>${esc(title({ kind: p.k, target: p.id }))}</span></button>` : ''; }).join(''); if (!items)
        return ''; return `<aside class="desktop-pins" aria-label="${tr("Favoris du bureau")}">${items}</aside>`; }
    function orbitPageTitle(p) { return tr(({ create: 'Créer', directory: 'Répertoire', desktop: 'Bureau', manage: 'Fenêtre', linked: 'Relations', settings: 'Réglages' })[p] || 'Orbital'); }
    function orbitalChoices(p, id) {
        if (p === 'chrono-event' && orbit?.event) {
            let e = get('events', orbit.event);
            if (e)
                return [['note', 'Ouvrir la fiche', 'open:event:' + e.id], ['edit', 'Modifier', 'form:event:' + e.id], ...(e.company ? [['building', 'Entreprise', 'open:company:' + e.company]] : []), ['time', 'Historique', 'history-record:event:' + e.id], ...(e.app ? [['folder', 'Candidature', 'open:app:' + e.app]] : []), ...(e.offer ? [['brief', 'Annonce', 'open:offer:' + e.offer]] : [])];
            return [['close', 'Fermer', 'orbit-close']];
        }
        let w = id ? findWin(id) : null, a = w ? actual(w) : null, c = '', personId = '';
        if (a?.kind === 'company' || a?.kind === 'timeline' || a?.kind === 'relations')
            c = a.target || '';
        else if (a?.kind === 'person') {
            personId = a.target;
            c = pe(a.target)?.companies?.[0] || '';
        }
        else if (a && collection[a.kind])
            c = get(collection[a.kind], a.target)?.company || '';
        let create = ['plus', 'Créer', 'orbit-sub:create', 'create'], repo = ['building', 'Répertoire', 'orbit-sub:directory'], search = ['search', 'Rechercher', 'search'], chronos = ['time', c ? 'Chronos lié' : 'Chronos', openAction('timeline', c)], relations = ['graph', c ? 'Constellation liée' : 'Constellation', openAction('relations', c)], desktop = ['grid', 'Bureau', 'orbit-sub:desktop'];
        if (p === 'root')
            return [create, repo, chronos, relations, search, desktop];
        if (p === 'window' && w) {
            let items = [create, repo, chronos, relations, ['layers', 'Fenêtre', 'orbit-sub:manage']];
            if (a?.kind === 'company' || a?.kind === 'person')
                items.push(['star', isPinned(a.kind, a.target) ? 'Désépingler' : 'Épingler', `pin:${a.kind}:${a.target}`]);
            return items;
        }
        if (p === 'create')
            return [['building', 'Entreprise', 'form:company', 'create'], ['people', 'Contact', 'form:person::' + c, 'create'], ['note', 'Échange', 'form:event::' + c + ':' + personId, 'create'], ['brief', 'Annonce', 'form:offer::' + c, 'create'], ['folder', 'Candidature', 'form:app::' + c, 'create'], ['calendar', 'Relance', 'form:task::' + c, 'create'], ['note', 'Document', 'form:doc::' + c, 'create']];
        if (p === 'directory')
            return [['building', 'Entreprises', 'module:companies'], ['people', 'Contacts', 'module:contacts'], ['brief', 'Annonces', 'module:offers'], ['folder', 'Candidatures', 'module:apps'], ['calendar', 'Agenda', 'module:agenda'], ['folder', 'Archives', 'module:archives'], ['note', 'Tous les modules', 'module-menu']];
        if (p === 'manage' && w)
            return [['move', 'Premier plan', 'focus:' + w.id], ['minus', 'Réduire', 'min:' + w.id], ['max', w.max ? 'Restaurer' : 'Maximiser', 'max:' + w.id], ['close', 'Fermer', 'close:' + w.id], ['eye', 'Concentration', 'concentration']];
        if (p === 'desktop')
            return [['home', 'Afficher bureau', 'desktop'], ['grid', 'Fenêtres', 'overview'], ['tile', 'Mosaïque', 'arrange:tile'], ['layers', 'Cascade', 'arrange:cascade'], ['eye', 'Concentration', 'concentration'], [st().dark ? 'sun' : 'moon', 'Thème', 'theme'], ['info', 'Réglages', 'orbit-sub:settings']];
        if (p === 'settings')
            return [['info', 'Aide', 'help'], ['reset', 'Rétablir bureau', 'reset-layout'], ['menu', 'Paramètres', 'module:settings']];
        return [create, repo, chronos, relations, search, desktop];
    }
    function orbitPoints(W, H, n) { let mobile = W <= 700, margin = 12, room = Math.min(W - 2 * margin, H - 2 * margin - 28), d = Math.min(mobile ? 266 : 286, Math.floor(room)); if (d < 248)
        return null; let bw = Math.floor(d * (mobile ? 54 / 266 : 60 / 286)), bh = bw, center = d / 2, radius = Math.floor(d * 105 / 286); let pts = Array.from({ length: n }, (_, i) => { let theta = -Math.PI / 2 + i * 2 * Math.PI / n; return { x: center + radius * Math.cos(theta), y: center + radius * Math.sin(theta) }; }); let fit = pts.every((p, i) => p.x - bw / 2 >= 3 && p.x + bw / 2 <= d - 3 && p.y - bh / 2 >= 3 && p.y + bh / 2 <= d - 3 && pts.slice(0, i).every(q => Math.abs(p.x - q.x) >= bw + 4 || Math.abs(p.y - q.y) >= bh + 4)); if (!fit)
        return null; return { d, x: margin, y: H - margin - d, center, pts, radius, bw, bh }; }
    function arrangeWindows(kind) { let v = visible(); if (!v.length) {
        render();
        toast(tr('Aucune fenêtre visible'));
        return;
    } st().showDesktop = false; let r = $('#workspace').getBoundingClientRect(); let n = v.length, cols = n <= 1 ? 1 : n <= 4 ? 2 : Math.min(3, Math.ceil(Math.sqrt(n))), rows = Math.ceil(n / cols); if (kind === 'tile' && (r.width / cols < 285 || r.height / rows < 180)) {
        kind = 'cascade';
        toast(tr('Cascade : espace insuffisant pour la mosaïque'));
    } v.sort((a, b) => a.z - b.z).forEach((w, i) => { w.max = false; if (kind === 'tile') {
        let col = i % cols, row = Math.floor(i / cols), c = row === rows - 1 && n % cols ? n % cols : cols;
        w.x = col * 100 / c + .5;
        w.y = row * 100 / rows + .5;
        w.w = 100 / c - 1;
        w.h = 100 / rows - 1;
    }
    else {
        let j = i % 8;
        w.x = 4 + j * 4;
        w.y = 3 + j * 3;
        w.w = 65;
        w.h = 74;
    } }); render(); }
    function orbitHTML() {
        let { page, win } = orbit, r = $('#workspace').getBoundingClientRect(), choices = orbitalChoices(page, win), geo = orbitPoints(r.width, r.height, choices.length), scope = page === 'chrono-event' ? (get('events', orbit.event)?.title || tr('Échange')) : win && findWin(win) ? winTitle(findWin(win)) : tr('Bureau'), sub = page !== 'root' && page !== 'window', titleText = sub ? orbitPageTitle(page) : 'Orbital';
        let shade = '<div class="orbital-shade" data-a="orbit-close"></div>', button = ([i, t, a, cl], style = '') => `<button class="orbital-choice ${cl || ''}" data-a="${esc(a)}" style="${style}" title="${esc(tr(t))}" aria-label="${esc(tr(t))}">${ico(i)}<span>${esc(tr(t))}</span>${a.startsWith('orbit-sub:') ? '<i class="branch-mark"></i>' : ''}</button>`;
        if (!geo)
            return shade + `<div class="orbital" role="group" aria-label="Menu Orbital"><div class="orbital-compact"><div class="row"><button class="iconbtn" data-a="${sub ? 'orbit-back' : 'orbit-close'}" aria-label="${sub ? 'Retour' : 'Fermer'}">${ico(sub ? 'back' : 'close')}</button><div class="grow"><b>${esc(titleText)}</b><div class="muted clip">${esc(scope)}</div></div></div><div class="compact-grid">${choices.map(c => button(c)).join('')}</div></div></div>`;
        let { d, x, y, center, pts, radius, bw, bh } = geo;
        return shade + `<div class="orbital" role="group" aria-label="Menu Orbital : ${esc(scope)}"><div class="orbital-caption v5-caption" style="left:${x}px;top:${y - 28}px;bottom:auto"><b>${esc(titleText)}</b><span>·</span><span class="scope">${esc(scope)}</span></div><div class="orbital-disc" style="left:${x}px;top:${y}px;width:${d}px;height:${d}px"><svg class="orbital-lines" viewBox="0 0 ${d} ${d}" aria-hidden="true"><circle class="disc-ring dashed" cx="${center}" cy="${center}" r="${radius}"/><circle class="disc-ring" cx="${center}" cy="${center}" r="${radius * .64}"/>${pts.map(p => `<line class="orbit-spoke" x1="${center}" y1="${center}" x2="${p.x}" y2="${p.y}"/>`).join('')}</svg><button class="orbital-center" style="left:${center}px;top:${center}px" data-a="${sub ? 'orbit-back' : 'orbit-close'}" title="${sub ? 'Retour' : 'Fermer'}" aria-label="${sub ? 'Retour au menu orbital' : 'Fermer le menu orbital'}">${sub ? ico('back') : 'c.'}</button>${choices.map((c, i) => button(c, `left:${pts[i].x}px;top:${pts[i].y}px;width:${bw}px;height:${bh}px;--ox:${(center - pts[i].x) * .28}px;--oy:${(center - pts[i].y) * .28}px;animation-delay:${i * 18}ms`)).join('')}</div></div>`;
    }
    function menuHTML() { let items = context.win ? [[['move', 'Mettre au premier plan', 'focus:' + context.win], ['minus', 'Réduire', 'min:' + context.win], ['max', 'Maximiser / restaurer', 'max:' + context.win], ['close', 'Fermer', 'close:' + context.win]], mode === 7 ? [['group', 'Regrouper avec…', 'group:' + context.win]] : [], mode === 5 ? [['layers', 'Déplacer vers un espace', 'move-space:' + context.win]] : []].flat() : [['plus', 'Créer un élément', 'create'], ['search', 'Rechercher', 'search'], ['grid', 'Toutes les fenêtres', 'overview'], ['building', 'Entreprises', 'module:companies'], ['time', 'Chronos', 'module:timeline'], ['graph', 'Constellation', 'module:relations'], ['reset', 'Réinitialiser le bureau', 'reset-layout']]; return `<div class="context-menu" style="left:${context.x}px;top:${context.y}px">${items.map(([i, t, a]) => `<button data-a="${a}">${ico(i)}${esc(tr(t))}</button>`).join('')}</div>`; }
    function v5Render() { cancelMotion(); const shell = $('#shell'); shell.className = `shell mode-3 ${st().dark ? 'dark' : 'light'}`; shell.innerHTML = toolbar() + `<div class="workspace" id="workspace"><div class="wallpaper"></div><div class="wallpaper-art" aria-hidden="true"><i></i><i></i><i></i></div>${desktopPins()}${layerHTML()}${overview ? overviewHTML() : ''}</div>` + (modal ? modalHTML() : ''); syncHeaderWindows(); let ws = $('#workspace'); if (orbit)
        ws.insertAdjacentHTML('beforeend', orbitHTML()); if (context)
        ws.insertAdjacentHTML('beforeend', menuHTML()); document.querySelectorAll('.window[data-win]').forEach(el => { let w = findWin(el.dataset.win); if (w) {
        el.querySelector('.winbody').scrollTop = actual(w).scroll || 0;
        let h = el.querySelector('.horizon,.chronoscroll');
        if (h)
            h.scrollLeft = actual(w).scrollX || 0;
        let preview = el.querySelector('[data-chrono-preview]');
        if (preview)
            el.append(preview);
    } }); }
    function modeChange(n) { rememberScroll(); mode = Math.max(1, Math.min(8, n)); overview = false; orbit = null; context = null; modal = null; render(); if (mode === 6 && !st().visited && innerWidth > 700) {
        st().visited = true;
        let r = $('#workspace').getBoundingClientRect();
        activateOrbit(Math.min(155, r.width / 2), Math.min(r.height - 150, r.height * .62));
    } }
    function showModal(m) { if (m.kind === 'form' && !m.id && m.campaign === undefined)
        m.campaign = activeCampaign()?.id || ''; retainDraftBeforeClose(); rememberScroll(); modal = m; overview = false; orbit = null; context = null; render(); setTimeout(() => { let e = $('.modal-body input:not([type=hidden]),.modal-body textarea'); if (e)
        e.focus(); }, 10); if (m.kind === 'form') {
        initDraft(m);
        loadOfferRevisions(m);
    } }
    function closeModal() { retainDraftBeforeClose(); modal = null; render(); }
    function options(arr, selected = '', blank = '', fn = x => x.id, txt = x => x.name) { return (blank ? `<option value="">${esc(tr(blank))}</option>` : '') + arr.map(x => `<option value="${esc(fn(x))}" ${Array.isArray(selected) ? selected.includes(fn(x)) ? 'selected' : '' : selected === fn(x) ? 'selected' : ''}>${esc(txt(x))}</option>`).join(''); }
    const input = (name, label, value = '', required = false, type = 'text') => `<label>${esc(tr(label))}${required ? ' *' : ''}<input name="${name}" type="${type}" value="${esc(value)}" ${required ? 'required' : ''}></label>`, textArea = (name, label, value = '', required = false) => `<label>${esc(tr(label))}${required ? ' *' : ''}<textarea name="${name}" ${required ? 'required' : ''}>${esc(value)}</textarea></label>`, selectField = (name, label, opts, required = false, multiple = false) => `<label>${esc(tr(label))}${required ? ' *' : ''}<select name="${name}" ${required ? 'required' : ''} ${multiple ? 'multiple' : ''}>${opts}</select></label>`, repeat = (key, label, values) => `<div class="repeat" data-repeat="${key}"><div class="row"><span class="grow muted">${label}</span>${ib('plus', tr('Ajouter une coordonnée'), 'add-repeat:' + key)}</div>${(values?.length ? values : ['']).map(v => `<div class="repeatline"><input name="${key}" value="${esc(v)}" aria-label="${label}">${ib('close', tr('Supprimer la ligne'), 'remove-repeat')}</div>`).join('')}</div>`;
    function v5FormHTML(m) { let k = m.kind, o = m.id ? get(collection[k], m.id) || {} : {}, c = o.company || m.company || '', companyOpts = options(db.companies, c, 'Choisir une entreprise'), today = new Date().toLocaleDateString('sv-SE'), base = ''; switch (k) {
        case 'company':
            base = input('name', tr('Raison sociale'), o.name, true) + `<div class="row">${input('sector', tr('Secteur'), o.sector)}${input('city', tr('Ville'), o.city)}</div>` + input('siren', 'SIREN', o.siren) + input('site', tr('Site web'), o.site) + input('tag', tr('Catégorie'), o.tag) + textArea('notes', 'Notes', o.notes);
            break;
        case 'person':
            base = `<div class="row">${input('first', tr('Prénom'), o.first, true)}${input('last', tr('Nom'), o.last, true)}</div>` + selectField('companies', 'Entreprises associées (Ctrl/cmd pour plusieurs)', options(db.companies, o.companies || (c ? [c] : [])), false, true) + repeat('phones', 'Téléphones', o.phones) + repeat('emails', 'E-mails', o.emails) + input('linkedin', 'LinkedIn', o.linkedin) + textArea('notes', 'Notes', o.notes);
            break;
        case 'event':
            base = selectField('company', tr('Entreprise'), companyOpts, true) + input('title', tr('Titre'), o.title, true) + `<div class="row">${input('date', 'Date de l’échange', o.date || today, true, 'date')}${input('time', tr('Heure'), o.time, false, 'time')}</div>` + selectField('type', 'Nature de l’échange', options(types, o.type || 'Courriel', '', x => x, x => x), true) + selectField('contacts', 'Interlocuteurs (sélection multiple)', options(db.contacts, o.contacts || (m.person ? [m.person] : []), '', x => x.id, p => person(p) + ' · ' + p.companies.map(companyName).join(', ')), false, true) + selectField('offer', tr('Annonce liée'), options(db.offers, o.offer || '', 'Aucune', x => x.id, x => x.title)) + selectField('app', tr('Candidature liée'), options(db.apps, o.app || '', 'Aucune', x => x.id, x => x.title)) + textArea('notes', 'Notes détaillées', o.notes);
            break;
        case 'offer':
            base = selectField('company', tr('Entreprise'), companyOpts, true) + input('title', 'Intitulé du poste', o.title, true) + input('date', 'Date de publication ou collecte', o.date || today, true, 'date') + `<div class="row">${input('contract', tr('Contrat'), o.contract || 'CDI')}${input('location', 'Localisation', o.location)}</div>` + input('salary', tr('Rémunération'), o.salary) + input('url', tr('URL d’origine'), o.url) + textArea('text', 'Texte intégral de l’annonce', o.text, true);
            break;
        case 'app': {
            let offer = get('offers', o.offer || m.offer);
            base = selectField('company', tr('Entreprise'), companyOpts, true) + input('title', tr('Intitulé'), o.title || offer?.title || '', true) + selectField('offer', tr('Annonce liée'), options(db.offers, o.offer || m.offer || '', 'Aucune', x => x.id, x => x.title)) + input('date', 'Date', o.date || today, true, 'date') + selectField('status', tr('Statut'), options(statuses, o.status || statuses[0], '', x => x, x => x), true) + textArea('notes', 'Notes', o.notes);
            break;
        }
        case 'task':
            base = selectField('company', tr('Entreprise'), companyOpts, true) + input('title', 'Action à effectuer', o.title, true) + input('date', tr('Échéance'), o.date || today, true, 'date') + textArea('notes', 'Notes', o.notes);
            break;
        case 'doc':
            base = selectField('company', tr('Entreprise'), companyOpts, true) + input('name', 'Nom du document fictif', o.name, true) + input('date', 'Date', o.date || today, true, 'date') + input('kind', tr('Catégorie'), o.kind) + textArea('content', 'Contenu de démonstration', o.content) + '<p class="hint">Simulation de document texte : aucun fichier n’est téléversé.</p>';
            break;
    } return `<form id="edit-form">${base}<div class="footer">${btn(tr('Annuler'), 'modal-close')}<button class="btn primary" type="submit">${ico('check')} ${tr('Enregistrer')}</button></div></form>`; }
    function v5AllResults(q) { let a = [...db.companies.map(c => ['company', c.id, c.name, c.sector + ' · ' + c.city, c]), ...db.contacts.map(p => ['person', p.id, person(p), p.companies.map(companyName).join(' · '), p]), ...db.offers.map(o => ['offer', o.id, o.title, companyName(o.company), o]), ...db.apps.map(a => ['app', a.id, a.title, companyName(a.company) + ' · ' + a.status, a]), ...sortEvents().map(e => ['event', e.id, e.title, companyName(e.company) + ' · ' + short(e.date), e]), ...db.tasks.map(t => ['task', t.id, t.title, companyName(t.company), t]), ...db.docs.map(d => ['doc', d.id, d.name, companyName(d.company), d])]; return a.filter(x => match(x, q)).slice(0, q ? 50 : 9); }
    function resultsHTML(q) { if (q.startsWith('>'))
        return commandRows(q); let a = allResults(q); return a.map(([k, id, t, s]) => `<button class="command-result" data-a="${openAction(k, id)}">${ico(kinds[k])}<span class="grow"><b>${esc(t)}</b><small>${esc(s)}</small></span><small>${labels[k]}</small></button>`).join('') || empty(tr('Aucun résultat')); }
    function modalHTML() { let m = modal, t = '', b = ''; switch (m.kind) {
        case 'help':
            t = 'Bureau Verre Orbital';
            b = `<p>Un bureau personnel multifenêtre, des surfaces en verre et un menu orbital contextuel. Les fiches, Chronos et Constellation partagent la même base de données.</p><div class="rule"></div><h3>${tr("À essayer")}</h3><p style="margin:8px 0 15px">Clic droit sur le fond ou sur une fiche, puis explore les branches du menu. Les trois points dans chaque en-tête donnent accès aux mêmes actions. Épingle une entreprise, affiche le bureau, puis range les fenêtres en mosaïque ou en cascade.</p><div class="notes"><b>${tr("Commandes communes")}</b><p style="margin-top:6px">${tr("Ctrl / Cmd + K : recherche globale")}<br>${tr("Échap : fermer un menu ou un dialogue")}<br>${tr("Double-clic sur un titre : maximiser / restaurer")}<br>${tr("Clic droit : menu Orbital contextuel, en bas à gauche")}<br>${tr("Sur mobile : une seule fenêtre au premier plan.")}</p></div><div class="rule"></div><p class="hint">Version de développement locale. Les données et les préférences sont enregistrées sur le serveur. Voir le rapport de conformité pour les limites.</p>`;
            break;
        case 'concepts':
            t = 'Les huit Bureaux';
            b = `<div class="lab-dialog-list">${modes.map((m, i) => `<button class="lab-choice" data-a="design:${i + 1}"><span class="number">${String(i + 1).padStart(2, '0')}</span><span class="grow"><b>${esc(m.name)}</b><small>${esc(m.line)}</small></span>${ico('arrow')}</button>`).join('')}</div>`;
            break;
        case 'modules':
            t = 'Ouvrir un module';
            b = `<div class="create-grid">${modules.map(([k, t, i]) => `<button data-a="module:${k}">${ico(i)}${t}</button>`).join('')}</div>`;
            break;
        case 'create':
            t = 'Créer';
            b = `<div class="create-grid">${Object.keys(labels).map(k => `<button data-a="form:${k}">${ico(kinds[k])}${labels[k]}</button>`).join('')}</div>`;
            break;
        case 'search':
            t = 'Recherche globale';
            b = `<input id="global-search" type="search" placeholder="${tr("Entreprise, contact, annonce, mot dans une note…")}" value="${esc(m.q || '')}" aria-label="${tr("Recherche globale")}"><div class="row wrap">${btn(tr('Recherche avancée'), 'open-advanced', 'search')}<small>Taper &gt; pour les commandes</small></div><div class="search-results" id="search-results">${resultsHTML(m.q || '')}</div>`;
            break;
        case 'form':
            t = (m.id ? 'Modifier — ' : 'Créer — ') + labels[m.formKind];
            b = formHTML({ ...m, kind: m.formKind });
            break;
        case 'new-space':
            t = 'Nouvel espace de travail';
            b = `<form id="space-form">${input('name', 'Nom de l’espace', '', true)}<div class="footer"><button type="submit" class="btn primary">${tr("Créer l’espace")}</button></div></form>`;
            break;
        case 'move-space':
            t = 'Déplacer la fenêtre';
            b = `<p class="muted" style="margin-bottom:12px">${esc(winTitle(findWin(m.id)))}</p><div class="lab-dialog-list">${st().spaces.filter(s => s.id !== st().space).map(s => `<button class="lab-choice" data-a="transfer:${m.id}:${s.id}">${ico('layers')}<span class="grow"><b>${esc(s.name)}</b><small>${s.windows.length} fenêtres</small></span>${ico('arrow')}</button>`).join('') || empty(tr('Créer d’abord un autre espace'))}</div>`;
            break;
        case 'group':
            t = 'Regrouper avec…';
            b = `<p class="muted" style="margin-bottom:12px">${tr("Les fiches seront réunies dans une fenêtre à onglets.")}</p><div class="lab-dialog-list">${wins().filter(w => w.id !== m.id).map(w => `<button class="lab-choice" data-a="merge:${m.id}:${w.id}">${ico(kinds[actual(w).kind])}<span class="grow"><b>${esc(winTitle(w))}</b><small>${w.group.length + 1} onglet${w.group.length ? 's' : ''}</small></span>${ico('arrow')}</button>`).join('') || empty(tr('Ouvrir une deuxième fenêtre pour la regrouper'))}</div>`;
            break;
        case 'reset':
            t = 'Réinitialiser la démonstration ?';
            b = `<p>${tr("Toutes les données de démonstration et la disposition du bureau seront réinitialisées.")}</p><div class="row" style="justify-content:flex-end;margin-top:20px">${btn(tr('Annuler'), 'modal-close')}${btn(tr('Réinitialiser'), 'reset-confirm', 'reset', 'primary')}</div>`;
            break;
    } return `<div class="modalback" data-modal-back><section class="modal${m.kind === 'form' ? ' form-modal' : ''}" role="dialog" aria-modal="true" aria-label="${esc(t)}"><div class="modal-head"><h2>${esc(t)}</h2>${ib('close', tr('Fermer'), 'modal-close')}</div><div class="modal-body">${b}</div></section></div>`; }
    function toast(t) { clearTimeout(toastTimer); $('.toast')?.remove(); let d = document.createElement('div'); d.className = 'toast'; d.setAttribute('role', 'status'); d.textContent = t; $('#shell').append(d); toastTimer = setTimeout(() => d.remove(), 2600); }
    function getActual(id) { for (let w of wins()) {
        if (w.id === id)
            return w;
        let g = w.group.find(g => g.id === id);
        if (g)
            return g;
    } return null; }
    function orbitDockPoint(win = null) { let r = $('#workspace').getBoundingClientRect(); let mobile = innerWidth <= 700; return { x: mobile ? 78 : 108, y: r.height - (mobile ? 96 : 108), win, page: win ? 'window' : 'root' }; }
    function activateOrbit(x, y, win = null) { let r = $('#workspace').getBoundingClientRect(); orbit = { x: Math.max(0, Math.min(r.width, x)), y: Math.max(0, Math.min(r.height, y)), win, page: win ? 'window' : 'root' }; context = null; overview = false; render(); }
    function v5Action(s, el) { cancelMotion(); lastActionRect = getRect(el); let [a, b = '', c = '', d = '', e = '', f = ''] = s.split(':'); rememberScroll(); if (!['orbit', 'orbit-close', 'orbit-sub', 'orbit-back', 'win-orbit'].includes(a))
        orbit = null; if (!['context', 'menu'].includes(a))
        context = null; switch (a) {
        case 'prev':
            modeChange(mode === 1 ? 8 : mode - 1);
            break;
        case 'next':
            modeChange(mode === 8 ? 1 : mode + 1);
            break;
        case 'design':
            modeChange(+b);
            break;
        case 'help':
        case 'concepts':
            showModal({ kind: a });
            break;
        case 'reset-demo':
            showModal({ kind: 'reset' });
            break;
        case 'reset-confirm':
            db = structuredClone(demo);
            states = {};
            states[3] = initial(3);
            modal = null;
            overview = false;
            render();
            toast(tr('Démonstration réinitialisée'));
            break;
        case 'reset-layout': {
            let old = st();
            states[mode] = initial(mode);
            st().dark = old.dark;
            st().pins = old.pins;
            st().focus = old.focus;
            overview = false;
            render();
            toast(tr('Bureau réinitialisé (données conservées)'));
            break;
        }
        case 'theme':
            st().dark = !st().dark;
            render();
            break;
        case 'module-menu':
            showModal({ kind: 'modules' });
            break;
        case 'module':
            modal = null;
            overview = false;
            openModule(b);
            break;
        case 'open':
            openWin(b, c);
            break;
        case 'focus':
            restoreWin(findWin(b));
            break;
        case 'task':
            toggleTask(b);
            break;
        case 'min':
            minWin(b);
            break;
        case 'max':
            toggleMax(b);
            break;
        case 'close':
            closeWin(b);
            break;
        case 'desktop':
            st().showDesktop = !st().showDesktop;
            overview = false;
            render();
            break;
        case 'overview':
            overview = !overview;
            modal = null;
            render();
            break;
        case 'concentration':
            st().focus = !st().focus;
            render();
            break;
        case 'layout':
            st().layout = +b;
            wins().forEach(w => w.max = false);
            render();
            break;
        case 'rail':
            st().railBottom = !st().railBottom;
            render();
            break;
        case 'space':
            if (st().spaces.some(x => x.id === b)) {
                st().space = b;
                st().showDesktop = false;
                overview = false;
                modal = null;
                fixFront();
                render();
            }
            break;
        case 'new-space':
            showModal({ kind: 'new-space' });
            break;
        case 'move-space':
            if (findWin(b))
                showModal({ kind: 'move-space', id: b });
            break;
        case 'transfer': {
            let w = findWin(b), t = st().spaces.find(s => s.id === c);
            if (w && t && t !== space()) {
                space().windows = wins().filter(x => x.id !== b);
                t.windows.push(w);
                t.front = w.id;
                fixFront();
                modal = null;
                render();
                toast('Fenêtre déplacée vers ' + t.name);
            }
            break;
        }
        case 'orbit':
            if (orbit) {
                orbit = null;
                render();
            }
            else {
                let p = orbitDockPoint();
                activateOrbit(p.x, p.y);
            }
            break;
        case 'orbit-close':
            orbit = null;
            render();
            break;
        case 'orbit-sub':
            if (orbit) {
                orbit.page = b;
                render();
            }
            break;
        case 'orbit-back':
            if (orbit) {
                orbit.page = orbit.page === 'settings' ? 'desktop' : orbit.win ? 'window' : 'root';
                render();
            }
            break;
        case 'win-orbit': {
            let p = orbitDockPoint(b);
            activateOrbit(p.x, p.y, b);
            break;
        }
        case 'arrange':
            arrangeWindows(b);
            break;
        case 'pin': {
            let i = st().pins.findIndex(p => p.k === b && p.id === c);
            if (i >= 0) {
                st().pins.splice(i, 1);
            }
            else {
                st().pins.push({ k: b, id: c });
            }
            render();
            toast(i >= 0 ? 'Favori retiré' : 'Fiche épinglée au bureau');
            break;
        }
        case 'group':
            if (findWin(b))
                showModal({ kind: 'group', id: b });
            break;
        case 'merge': {
            let x = findWin(b), y = findWin(c);
            if (x && y && x !== y) {
                let children = y.group;
                y.group = [];
                y.activeGroup = '';
                x.group.push(y, ...children);
                x.activeGroup = y.id;
                space().windows = wins().filter(w => w !== y);
                selectFront(x);
                modal = null;
                render();
                toast(tr('Fenêtres regroupées'));
            }
            break;
        }
        case 'group-tab': {
            let w = findWin(b);
            if (w) {
                w.activeGroup = c === w.id ? '' : c;
                selectFront(w);
                render();
            }
            break;
        }
        case 'detach': {
            let w = findWin(b), g = w?.group.find(x => x.id === c);
            if (g) {
                w.group = w.group.filter(x => x !== g);
                w.activeGroup = '';
                g.max = false;
                g.x = Math.min(100 - g.w, 20);
                g.y = Math.min(100 - g.h, 12);
                wins().push(g);
                selectFront(g);
                render();
            }
            break;
        }
        case 'search':
            showModal({ kind: 'search', q: '' });
            break;
        case 'create':
            showModal({ kind: 'create' });
            break;
        case 'form':
            showModal({ kind: 'form', formKind: b, id: c, company: d, person: e, offer: f });
            break;
        case 'modal-close':
            closeModal();
            break;
        case 'tab': {
            let w = getActual(b);
            if (w) {
                w.tab = c;
                w.scroll = 0;
                render();
            }
            break;
        }
        case 'chrono': {
            let w = getActual(b);
            if (w) {
                w.chrono = w.chrono === 'vertical' ? 'horizontal' : 'vertical';
                render();
            }
            break;
        }
        case 'gselect': {
            let w = getActual(b);
            if (w) {
                w.selected = c;
                render();
            }
            break;
        }
        case 'gzoom': {
            let w = getActual(b);
            if (w) {
                w.zoom = Math.max(.65, Math.min(2.5, w.zoom + Number(c) * .2));
                render();
            }
            break;
        }
        case 'greset': {
            let w = getActual(b);
            if (w) {
                w.zoom = 1;
                w.panX = 0;
                w.panY = 0;
                render();
            }
            break;
        }
        case 'tasktoggle': {
            let t = get('tasks', b);
            if (t) {
                t.done = !t.done;
                render();
                toast(t.done ? 'Relance terminée' : 'Relance réouverte');
            }
            break;
        }
        case 'add-repeat': {
            let wrap = el.closest('.modal').querySelector('[data-repeat="' + b + '"]');
            let div = document.createElement('div');
            div.className = 'repeatline';
            div.innerHTML = `<input name="${b}" ${b === 'tags' ? 'list="tag-choices"' : ''} aria-label="${b === 'emails' ? 'E-mail' : b === 'tags' ? 'Étiquette' : 'Téléphone'}">${ib('close', tr('Supprimer la ligne'), 'remove-repeat')}`;
            if (wrap.hasAttribute('data-coordinate')) {
                wrap.insertAdjacentHTML('beforeend', coordinateLine(b, '', ''));
                wrap.lastElementChild.querySelector('input').focus();
            }
            else {
                wrap.append(div);
                div.querySelector('input').focus();
            }
            if ($('#edit-form'))
                scheduleDraft($('#edit-form'));
            break;
        }
        case 'remove-repeat':
            el.closest('.repeatline')?.remove();
            if ($('#edit-form'))
                scheduleDraft($('#edit-form'));
            break;
    } }
    function v5SaveForm(form) { lastActionRect = getRect(form.querySelector('button[type=submit]')); let m = modal, k = m.formKind, fd = new FormData(form), prev = m.id ? get(collection[k], m.id) : null, o = Object.fromEntries([...fd.entries()].map(([key, v]) => [key, typeof v === 'string' ? v.trim() : v])); if ((k === 'company' && !o.name) || (k === 'person' && (!o.first || !o.last)) || (['event', 'offer', 'app', 'task'].includes(k) && !o.title) || (k === 'doc' && !o.name)) {
        toast(tr('Compléter les champs obligatoires'));
        return;
    } if (k === 'person') {
        o.companies = fd.getAll('companies');
        o.phones = fd.getAll('phones').map(s => s.trim()).filter(Boolean);
        o.emails = fd.getAll('emails').map(s => s.trim()).filter(Boolean);
    } if (k === 'event') {
        o.contacts = fd.getAll('contacts');
        if (o.offer && get('offers', o.offer)?.company !== o.company) {
            toast(tr('Choisir une annonce de la même entreprise'));
            return;
        }
        if (o.app && get('apps', o.app)?.company !== o.company) {
            toast(tr('Choisir une candidature de la même entreprise'));
            return;
        }
    } if (k === 'app' && o.offer && get('offers', o.offer)?.company !== o.company) {
        toast(tr('Choisir une annonce de la même entreprise'));
        return;
    } if (k === 'company') {
        o.logo = (o.name.split(/\s+/).slice(0, 2).map(s => s[0] || '').join('').toUpperCase() || 'E');
        o.colors = prev?.colors || ['#dcebe3', '#32654e'];
    } if (k === 'task')
        o.done = prev?.done || false; o.id = prev?.id || 'u' + Date.now() + '_' + serial++; if (prev)
        Object.assign(prev, o);
    else
        db[collection[k]].push(o); modal = null; openWin(k, o.id); toast(tr('Enregistrement simulé effectué')); }
    // Persisted application integration; V5's desktop engine remains the visual reference.
    let csrf = '', preferences = {}, prefTimer = 0, prefBusy = false, prefPending = false, prefFlight = null, lastPref = '', loaded = false, pendingData = false, saveInProgress = false, searchSequence = 0;
    let reminderNotices = [];
    let relationData = { companies: [], transmissions: [], merges: [] };
    const apiBase = 'api/v1/';
    async function api(route, method = 'GET', data = null, extra = {}) {
        const headers = { ...extra };
        if (method !== 'GET') {
            headers['X-CSRF-Token'] = csrf;
            if (data !== null && !(data instanceof Blob) && !(data instanceof FormData)) {
                headers['Content-Type'] = 'application/json';
                data = JSON.stringify(data);
            }
        }
        const r = await fetch(apiBase + route, { method, headers, body: data, credentials: 'same-origin', cache: 'no-store' });
        if (r.status === 401) {
            location.reload();
            throw new Error('Session expirée');
        }
        ;
        let d = await r.json();
        if (!r.ok) {
            const e = new Error(d.error || 'Erreur serveur');
            e.status = r.status;
            throw e;
        }
        return d;
    }
    function onError(e) { toast(tr(e?.message || String(e))); }
    function safeDesktop(raw) { let result = initial(3), current = result.spaces[0], source = raw?.spaces?.[0]; if (!source || !Array.isArray(source.windows))
        return result; let seen = new Set(), keys = new Set(); const clamp = (v, d, min, max) => typeof v === 'number' && Number.isFinite(v) ? Math.min(max, Math.max(min, v)) : d; for (const x of source.windows.slice(0, 100)) {
        if (!x || typeof x.id !== 'string' || !/^w[0-9]{1,9}$/.test(x.id) || seen.has(x.id) || !Object.hasOwn(kinds, x.kind) || typeof x.target !== 'string' || !/^[a-zA-Z0-9_-]{0,80}$/.test(x.target))
            continue;
        const key = x.kind + ':' + x.target;
        if (keys.has(key))
            continue;
        keys.add(key);
        seen.add(x.id);
        let w = make(x.kind, x.target);
        w.id = x.id;
        w.w = clamp(x.w, 48, 15, 100);
        w.h = clamp(x.h, 76, 15, 100);
        w.x = clamp(x.x, 12, 0, 100 - w.w);
        w.y = clamp(x.y, 10, 0, 100 - w.h);
        w.z = clamp(x.z, 1, 1, 100000000);
        w.min = x.min === true;
        w.max = x.max === true;
        if (x.savedSeeded === true)
            w.savedSeeded = true;
        for (const f of ['tab', 'filter', 'scope', 'type', 'chrono', 'view', 'selected', 'chronoFrom', 'chronoTo', 'chronoOrigin', 'graphLayer', 'graphDepth', 'agendaMode', 'agendaDate', 'statTab', 'statFrom', 'statTo', 'statCompany', 'statCampaign', 'statSector', 'statTag', 'statLocation', 'statStatus', 'statArchived', 'statUnit', 'statCompare', 'statTrendKind', 'statTrendPage', 'searchCriteria', 'dirTag', 'dirCompany', 'dirFacet', 'dirContract', 'dirPlace', 'dirFrom', 'dirTo', 'dirSort', 'dirCompleted', 'dirSize', 'dirPage', 'archiveQuery', 'archiveKind', 'archiveState', 'archivePage', 'chronoScale', 'chronoAnchor', 'chronoTag', 'chronoCompanies', 'chronoContacts', 'chronoOffers', 'chronoApps', 'chronoArchived', 'chronoMini', 'chronoIdle', 'graphLayout', 'graphQuery', 'graphTags', 'graphSector', 'graphArchived', 'graphCollapse', 'graphExpanded', 'graphPage', 'graphLinkPage'])
            if (typeof x[f] === 'string' && x[f].length < 2000)
                w[f] = x[f];
        for (const f of ['scroll', 'scrollX', 'panX', 'panY', 'zoom'])
            w[f] = clamp(x[f], w[f] || 0, -100000, 100000);
        for (let f of ['chronoFrom', 'chronoTo', 'chronoAnchor', 'agendaDate', 'statFrom', 'statTo', 'dirFrom', 'dirTo'])
            if (w[f] && (!/^\d{4}-\d{2}-\d{2}$/.test(w[f]) || !Number.isFinite(Date.parse(w[f]))))
                delete w[f];
        if (w.chronoFrom && w.chronoTo && w.chronoFrom > w.chronoTo)
            delete w.chronoTo;
        if (x.graphNodes && typeof x.graphNodes === 'object') {
            w.graphNodes = {};
            for (let [id, pos] of Object.entries(x.graphNodes).slice(0, 512))
                if (/^[0-9a-f-]{36}$/.test(id) && Array.isArray(pos) && pos.length === 2 && pos.every(Number.isFinite))
                    w.graphNodes[id] = pos.map(v => Math.max(-10000, Math.min(10000, v)));
        }
        current.windows.push(w);
    } current.front = seen.has(source.front) ? source.front : current.windows.at(-1)?.id || ''; result.dark = raw.dark !== false; result.focus = raw.focus === true; result.showDesktop = raw.showDesktop === true; result.pins = (Array.isArray(raw.pins) ? raw.pins : []).filter(p => p && (Object.hasOwn(collection, p.k) || ['searchview', 'timeline', 'relations'].includes(p.k)) && typeof p.id === 'string' && /^[a-zA-Z0-9_-]{1,80}$/.test(p.id)).slice(0, 200); return result; }
    async function boot() { try {
        const session = await api('session');
        sessionInfo = session;
        csrf = session.csrf;
        [db, preferences] = await Promise.all([api('snapshot'), api('preferences')]);
        if (preferences.desktop && Array.isArray(preferences.desktop.spaces) && preferences.desktop.spaces.length === 1) {
            states[3] = safeDesktop(preferences.desktop);
            let ids = wins().map(w => Number(w.id.slice(1)) || 0);
            serial = Math.max(2, ...ids) + 1;
            z = Math.max(1, ...wins().map(w => w.z || 0));
            fixFront();
        }
        ;
        if (typeof preferences.dark === 'boolean')
            st().dark = preferences.dark;
        loaded = true;
        try {
            const n = await api("reminders");
            if (Array.isArray(n))
                reminderNotices = n;
        }
        catch (e) { }
        ;
        seedNotices();
        setInterval(pollSignals, 30000);
        await refreshRelations();
        lastPref = JSON.stringify(prefBody());
        render();
        const stream = new EventSource(apiBase + 'stream');
        stream.addEventListener('ready', () => refreshData());
        stream.addEventListener('change', () => refreshData());
        stream.onerror = () => { if (!document.hidden)
            api('session').catch(() => { }); };
        document.addEventListener('visibilitychange', () => { if (!document.hidden)
            refreshData(); });
    }
    catch (e) {
        document.getElementById('shell').textContent = 'Impossible de charger Corpodex : ' + e.message;
    } }
    function prefBody() { let copy = { ...preferences, dark: st().dark }; delete copy.rev; if (innerWidth > 700)
        copy.desktop = structuredClone(st()); return copy; }
    function queuePrefs() { if (!loaded)
        return; clearTimeout(prefTimer); prefTimer = setTimeout(savePreferences, 450); }
    function adoptPreferences(remote, notice = false) { clearTimeout(prefTimer); preferences = remote; if (innerWidth > 700 && remote.desktop?.spaces?.length === 1) {
        cancelMotion();
        states[3] = safeDesktop(remote.desktop);
        serial = Math.max(2, ...wins().map(w => Number(w.id.slice(1)) || 0)) + 1;
        z = Math.max(1, ...wins().map(w => w.z || 0));
        fixFront();
    } if (typeof remote.dark === 'boolean')
        st().dark = remote.dark; lastPref = JSON.stringify(prefBody()); if (notice)
        toast(tr('Le profil serveur a changé ailleurs : sa composition est restaurée.')); }
    function savePreferences() {
        if (prefFlight) {
            prefPending = true;
            return prefFlight;
        }
        let body = prefBody(), str = JSON.stringify(body);
        if (str === lastPref)
            return Promise.resolve();
        prefBusy = true;
        prefFlight = (async () => { try {
            const result = await api('preferences', 'PATCH', { ...body, rev: preferences.rev });
            const newer = prefBody();
            if (JSON.stringify(newer) !== str) {
                preferences = { ...newer, rev: result.rev };
                prefPending = true;
            }
            else
                preferences = result;
            lastPref = str;
        }
        catch (e) {
            if (e.message.includes('révision')) {
                adoptPreferences(await api('preferences'), true);
                render();
            }
            else
                onError(e);
        }
        finally {
            prefBusy = false;
            prefFlight = null;
            if (prefPending) {
                prefPending = false;
                queuePrefs();
            }
        } })();
        return prefFlight;
    }
    function render() { if (preferences.themeMode)
        st().dark = preferences.themeMode === 'auto' ? matchMedia('(prefers-color-scheme: dark)').matches : preferences.themeMode === 'dark'; document.documentElement.lang = preferences.language === 'en' ? 'en' : 'fr'; let oldForm = modal?.kind === 'form' ? $('#edit-form') : null; let oldModal = oldForm?.closest('.modal'); v5Render(); if (oldModal && modal?.kind === 'form' && draftStates.has(modal)) {
        let fresh = $('#edit-form')?.closest('.modal');
        if (fresh)
            fresh.replaceWith(oldModal);
    } let sh = $('#shell'); sh.style.setProperty('--user-opacity', String((preferences.opacity || 78) / 100)); sh.style.setProperty('--user-blur', (preferences.blur ?? 4) + 'px'); applyWorkspaceStyle(sh); queuePrefs(); }
    async function refreshData() { if (modal?.kind === 'form' || saveInProgress || drag) {
        pendingData = true;
        return;
    } try {
        db = await api('snapshot');
        if (!prefBusy && !modal && !document.querySelector('#lab-dialog') && !drag && JSON.stringify(prefBody()) === lastPref) {
            let remote = await api('preferences');
            if (!prefBusy && !modal && !document.querySelector('#lab-dialog') && !drag && JSON.stringify(prefBody()) === lastPref && Number(remote.rev) > Number(preferences.rev))
                adoptPreferences(remote);
        }
        const n = await api('reminders');
        if (Array.isArray(n))
            reminderNotices = n;
        await refreshRelations();
        invalidateStatistics();
        invalidateAdvanced();
        pollSignals();
        pendingData = false;
        rememberScroll();
        render();
    }
    catch (e) {
        onError(e);
    } }
    function title(w) { let saved = namedView(w); if (saved)
        return (w.kind === 'timeline' ? 'Chronos' : 'Constellation') + ' · ' + saved.name; if (w.kind === 'searchview')
        return searchViewTitle(w); if (['timeline', 'relations', 'agenda', 'apps', 'docs'].includes(w.kind) && get('campaigns', w.target))
        return tr(w.kind === 'timeline' ? 'Chronos' : w.kind === 'relations' ? 'Constellation' : modules.find(m => m[0] === w.kind)?.[1] || w.kind) + ' · ' + get('campaigns', w.target).title; if (w.kind === 'campaign')
        return get('campaigns', w.target)?.title || 'Campagne'; if (w.kind === 'timeline' && w.target && pe(w.target))
        return 'Chronos · ' + person(pe(w.target)); return v5Title(w); }
    const active = a => (a || []).filter(o => o.state === 'active');
    const rowFor = (kind, o) => ({ companies: companyRow, contacts: personRow, offers: offerRow, apps: appRow, docs: docRow }[kind] || ((x) => entity(kind === 'events' ? 'event' : kind === 'campaigns' ? 'campaign' : 'task', x.id, x.title, x.status || x.type || x.date || '', ico('note'))))(o);
    const singular = { companies: 'company', contacts: 'person', offers: 'offer', apps: 'app', events: 'event', tasks: 'task', docs: 'doc', campaigns: 'campaign' };
    const completedStatuses = new Set(['Acceptée', 'Refusée par entreprise', 'Refusée par candidat', 'Retirée', 'Sans réponse']);
    function listContents(w) {
        const k = w.kind, f = singular[k], t = tr(modules.find(m => m[0] === k)?.[1] || k), view = w.view || 'list', members = get('campaigns', w.target) ? campaignMembers(w.target) : null, all = active(db[k]).filter(x => !members || members[k]?.has(x.id)), label = o => o.name || o.title || person(o);
        let a = all.filter(x => (match(x, w.filter) || match(companyName(x.company), w.filter) || (x.companies || []).some(c => match(companyName(c), w.filter))) && (!w.dirTag || x.tag === w.dirTag || (x.tags || []).includes(w.dirTag)) && (!w.dirCompany || x.company === w.dirCompany || (x.companies || []).includes(w.dirCompany)) && (!w.dirFacet || (x.status || x.publication || x.kind || x.sector || x.type) === w.dirFacet) && (!w.dirContract || x.contract === w.dirContract) && (!w.dirPlace || match(x.location || x.city || '', w.dirPlace)) && (!w.dirFrom || x.date >= w.dirFrom) && (!w.dirTo || x.date <= w.dirTo) && (k !== 'apps' || w.dirCompleted === 'yes' || !completedStatuses.has(x.status)));
        let counts = new Map();
        if (w.dirSort === 'interactions')
            for (const e of db.events.filter(x => x.state !== 'trash' && x.automatic !== 'true'))
                for (const id of [e.company, ...(e.contacts || [])].filter(Boolean))
                    counts.set(id, (counts.get(id) || 0) + 1);
        a.sort((x, y) => w.dirSort === 'recent' ? String(y.updated).localeCompare(x.updated) : w.dirSort === 'interactions' ? (counts.get(y.id) || 0) - (counts.get(x.id) || 0) || label(x).localeCompare(label(y), profileLocale()) : w.dirSort === 'date' ? String(y.date || '').localeCompare(x.date || '') : label(x).localeCompare(label(y), profileLocale(), { sensitivity: 'base' }));
        let size = Number(w.dirSize || 25);
        if (![25, 50, 100].includes(size))
            size = 25;
        let pages = Math.max(1, Math.ceil(a.length / size)), page = Math.min(pages, Math.max(1, Number(w.dirPage) || 1));
        w.dirPage = String(page);
        let data = a.slice((page - 1) * size, page * size), select = (name, values, blank) => `<select data-change="${name}:${w.id}" aria-label="${esc(blank)}">${options(values, w[name] || '', blank, x => typeof x === 'string' ? x : x.id, x => typeof x === 'string' ? x : x.name)}</select>`, views = select('view', [], '');
        views = `<select data-change="view:${w.id}" aria-label="${tr("Présentation")}">${[['list', 'Liste'], ['cards', 'Cartes'], ['table', 'Tableau'], ...(k === 'apps' ? [['kanban', 'Kanban']] : []), ...(k === 'docs' ? [['tree', 'Arborescence']] : [])].map(([v, l]) => `<option value="${v}" ${view === v ? 'selected' : ''}>${esc(tr(l))}</option>`).join('')}</select>`;
        const facets = [...new Set(all.map(x => x.status || x.publication || x.kind || x.sector || x.type).filter(Boolean))].sort();
        let filters = `<details class="directory-filters" ${w.dirTag || w.dirCompany || w.dirFacet || w.dirContract || w.dirPlace || w.dirFrom || w.dirTo ? 'open' : ''}><summary>${tr("Filtres et tri")}</summary><div class="row wrap">${select('dirTag', allTags(), tr('Toutes étiquettes'))}${k !== 'companies' ? select('dirCompany', active(db.companies), tr('Toutes entreprises')) : ''}${select('dirFacet', facets, tr('Tous statuts / catégories'))}${k === 'offers' ? select('dirContract', [...new Set(all.map(x => x.contract).filter(Boolean))], tr('Tous contrats')) : ''}${k === 'offers' || k === 'companies' ? `<input data-change="dirPlace:${w.id}" placeholder="${tr("Lieu")}" value="${esc(w.dirPlace || '')}">` : ''}${['offers', 'apps', 'events', 'docs'].includes(k) ? `<label>${tr("Du")}<input type="date" data-change="dirFrom:${w.id}" value="${esc(w.dirFrom || '')}"></label><label>${tr("Au")}<input type="date" data-change="dirTo:${w.id}" value="${esc(w.dirTo || '')}"></label>` : ''}<select data-change="dirSort:${w.id}" aria-label="${esc(tr("Tri"))}">${[['name', 'Alphabétique'], ['recent', 'Modification récente'], ['date', 'Date métier'], ...(['companies', 'contacts'].includes(k) ? [['interactions', 'Nombre d’échanges']] : [])].map(([v, l]) => `<option value="${v}" ${w.dirSort === v ? 'selected' : ''}>${esc(tr(l))}</option>`).join('')}</select>${k === 'apps' ? `<select data-change="dirCompleted:${w.id}"><option value="no">${tr("Candidatures ouvertes")}</option><option value="yes" ${w.dirCompleted === 'yes' ? 'selected' : ''}>${tr("Inclure les terminées")}</option></select>` : ''}${btn(tr('Effacer les filtres'), 'directory-clear:' + w.id, 'reset')}</div></details>`;
        let rows = view === 'tree' && k === 'docs' ? documentTree(data, a, w.id, w.dirFacet) : view === 'cards' ? `<div class="app-grid">${data.map(o => `<div class="app-card">${rowFor(k, o)}${tagChips(o)}</div>`).join('')}</div>` : view === 'table' ? `<div class="stat-table-scroll"><table class="data-table"><thead><tr><th>${tr("Nom / intitulé")}</th><th>${tr("Contexte")}</th><th>${tr("État")}</th><th>${tr("Étiquettes")}</th></tr></thead><tbody>${data.map(o => `<tr data-a="open:${f}:${o.id}"><td>${esc(label(o))}</td><td>${esc(o.city || companyName(o.company) || (o.companies || []).map(companyName).join(', '))}</td><td>${esc(o.status || o.publication || 'Actif')}</td><td>${tagChips(o)}</td></tr>`).join('')}</tbody></table></div>` : view === 'kanban' ? `<div class="kanban">${statuses.filter(st => w.dirCompleted === 'yes' || !completedStatuses.has(st)).map(st => `<div class="kanban-col" data-status="${esc(st)}"><b>${esc(tr(st))}</b>${data.filter(o => o.status === st).map(o => `<button draggable="true" data-app="${o.id}" data-a="open:app:${o.id}">${esc(o.title)}<small>${esc(companyName(o.company))}</small></button>`).join('')}</div>`).join('')}</div>` : data.map(o => `<div>${rowFor(k, o)}${tagChips(o)}</div>`).join('');
        let nav = `<div class="row wrap directory-nav"><small class="grow">${a.length} résultat(s) · page ${page}/${pages}</small><select aria-label="${tr("Taille de page")}" data-change="dirSize:${w.id}">${[25, 50, 100].map(n => `<option ${size === n ? 'selected' : ''}>${n}</option>`).join('')}</select>${btn('‹', 'directory-page:' + w.id + ':-1')}${btn('›', 'directory-page:' + w.id + ':1')}</div>`;
        return header(t, `${all.length} fiche(s)${get('campaigns', w.target) ? ' · ' + get('campaigns', w.target).title : ''}`, btn(tr('Ajouter'), get('campaigns', w.target) ? 'campaign-create:' + f + ':' + w.target : 'form:' + f, 'plus', 'primary') + (k === 'docs' ? btn(tr('Import multiple'), 'batch-import:' + (get('campaigns', w.target) ? w.target : ''), 'folder') : '')) + (k === 'docs' ? `<div class="document-drop" data-doc-drop="${esc(get('campaigns', w.target) ? w.target : '')}">${tr('Déposer des fichiers ici')}</div>` : '') + `<div class="row">${searchField(w, tr('Rechercher…'))}${views}</div>${filters}<div class="listrows" data-list="${w.id}" style="margin-top:8px">${nav}${rows || empty(tr('Aucun résultat'))}</div>`;
    }
    const textFields = { company: [['name', 'Raison sociale', 1], ['tradeName', 'Nom commercial'], ['country', 'Pays', 1], ['sector', 'Secteur'], ['siren', 'SIREN'], ['siret', 'SIRET'], ['legalForm', 'Forme juridique'], ['ape', 'APE'], ['address', 'Adresse'], ['postalCode', 'Code postal'], ['city', 'Ville'], ['employees', 'Effectif'], ['site', 'Site internet'], ['linkedin', 'LinkedIn'], ['career', 'Page carrières'], ['phone', 'Téléphone'], ['email', 'E-mail'], ['description', 'Activité', 0, 'area'], ['notes', 'Notes personnelles', 0, 'area']], person: [['first', 'Prénom'], ['last', 'Nom', 1], ['linkedin', 'LinkedIn'], ['notes', 'Notes', 0, 'area']], offer: [['title', 'Intitulé', 1], ['date', 'Publication', 0, 'date'], ['deadline', 'Date limite', 0, 'date'], ['ref', 'Référence'], ['source', 'Source'], ['contract', 'Contrat'], ['location', 'Lieu'], ['salary', 'Rémunération'], ['salaryMin', 'Minimum'], ['salaryMax', 'Maximum'], ['currency', 'Devise'], ['remote', 'Télétravail'], ['workingTime', 'Temps de travail'], ['url', 'URL d’origine'], ['text', 'Texte intégral', 1, 'area'], ['notes', 'Notes', 0, 'area']], app: [['title', 'Intitulé', 1], ['date', 'Date d’envoi', 0, 'date'], ['channel', 'Canal'], ['salary', 'Rémunération attendue'], ['closed', 'Clôture', 0, 'date'], ['reason', 'Motif'], ['feedback', 'Retour recruteur', 0, 'area'], ['proposal', 'Proposition'], ['conditions', 'Conditions', 0, 'area'], ['notes', 'Notes', 0, 'area']], event: [['title', 'Titre', 1], ['date', 'Date', 1, 'date'], ['time', 'Heure', 0, 'time'], ['place', 'Lieu'], ['notes', 'Compte rendu', 0, 'area']], task: [['title', 'Action', 1], ['date', 'Échéance', 0, 'date'], ['time', 'Heure', 0, 'time'], ['endTime', 'Fin', 0, 'time'], ['place', 'Lieu'], ['video', 'Lien visioconférence'], ['notes', 'Notes', 0, 'area']], doc: [['name', 'Titre', 1], ['kind', 'Catégorie', 1], ['date', 'Date', 0, 'date'], ['description', 'Description', 0, 'area'], ['notes', 'Notes', 0, 'area']], campaign: [['title', 'Intitulé', 1], ['date', 'Début', 0, 'date'], ['end', 'Fin', 0, 'date'], ['color', 'Couleur'], ['notes', 'Notes personnelles', 0, 'area']] };
    function formHTML(m) { let k = m.kind, o = m.id ? get(collection[k], m.id) || {} : {}, c = o.company || m.company || '', base = '', prose = '', today = profileDay(); const sel = (n, l, arr, val, req = false) => selectField(n, l, options(arr, val || '', req ? 'Choisir' : 'Aucun', x => x, x => ['status', 'publication', 'interest', 'direction', 'priority', 'repeatMode'].includes(n) || (n === 'type' && k === 'app') ? tr(x) : x), req); const ref = (n, l, arr, val, req = false, multi = false) => selectField(n, l, options(arr.filter(x => x.state !== 'trash'), val || '', multi ? '' : req ? 'Choisir' : 'Aucun', x => x.id, x => x.name || x.title || person(x)), req, multi); if (k !== 'company' && k !== 'campaign') {
        if (k === 'person') {
            base += ref('companies', tr('Entreprise actuelle'), db.companies, o.companies || [c]);
            base += coordinateRepeat('phones', tr('Téléphones'), o.phones, o.phoneLabels) + coordinateRepeat('emails', tr('E-mails'), o.emails, o.emailLabels);
        }
        else
            base += ref('company', tr('Entreprise'), db.companies, c, k === 'offer' || k === 'app');
    } ; if (['event', 'task', 'doc'].includes(k))
        base += ref('contacts', tr('Contacts liés'), db.contacts, o.contacts || (m.person ? [m.person] : []), false, true); if (['app', 'event', 'task', 'doc'].includes(k))
        base += ref('offer', tr('Annonce liée'), db.offers, o.offer || m.offer); if (['event', 'task', 'doc'].includes(k))
        base += ref('app', tr('Candidature liée'), db.apps, o.app); if (['app', 'task'].includes(k))
        base += ref('campaign', tr('Campagne'), db.campaigns, o.campaign || (m.id ? '' : m.campaign)); if (['offer', 'app'].includes(k))
        base += ref('contact', tr('Contact référent'), db.contacts, o.contact); if (k === 'offer') {
        base += sel('publication', 'Publication', ['Active', 'Expirée', 'Retirée', 'Inconnu'], o.publication || 'Inconnu', true) + sel('interest', tr('Intérêt'), ['À étudier', 'Intéressante', 'Prioritaire', 'Non retenue'], o.interest || 'À étudier', true);
    } if (k === 'app')
        base += selectField('offerVersion', tr('Version exacte de l’annonce'), '<option value="">Version actuelle</option>') + sel('type', 'Type', ['Réponse à une annonce', 'Spontanée', 'Sollicitation recruteur'], o.type || 'Réponse à une annonce', true) + sel('status', tr('Statut'), statuses, o.status || 'Brouillon', true); if (k === 'event')
        base += sel('type', tr('Nature'), catalogNames('eventTypes', [o.type]), o.type || 'Courriel', true) + sel('direction', tr('Sens'), ['Entrant', 'Sortant', 'Réciproque'], o.direction); if (k === 'task')
        base += sel('type', tr('Nature'), catalogNames('taskTypes', [o.type]), o.type || 'Relance', true) + sel('status', tr('Statut'), ['À faire', 'En cours', 'Terminée', 'Annulée'], o.status || 'À faire', true) + sel('priority', tr('Priorité'), ['Basse', 'Normale', 'Haute'], o.priority); if (k === 'campaign')
        base += sel('status', tr('Statut'), ['Préparation', 'Active', 'En pause', 'Terminée', 'Abandonnée'], o.status || 'Préparation', true); for (let [n, l, req, t] of (textFields[k] || [])) {
        let v = o[n] ?? (n === 'country' ? 'France' : n === 'currency' ? (preferences.defaultCurrency || 'EUR') : n === 'date' && k === 'event' ? today : n === 'date' && k === 'task' ? (m.date || '') : n === 'title' && k === 'app' ? get('offers', m.offer)?.title || '' : '');
        if (t === 'area') {
            prose += richEditor(n, l, v, !!req);
            continue;
        }
        base += (['kind', 'contract', 'source', 'channel', 'sector'].includes(n) ? `<label>${esc(tr(l))}${req ? ' *' : ''}<input name="${n}" list="catalog-${n}" value="${esc(v)}" ${req ? 'required' : ''}><datalist id="catalog-${n}">${catalogNames(({ kind: 'documentKinds', contract: 'contracts', source: 'sources', channel: 'channels', sector: 'sectors' })[n], [v]).map(x => `<option value="${esc(x)}">`).join('')}</datalist></label>` : input(n, l, v, !!req, t || 'text'));
    } ; if (k === 'task')
        base += input('reminder', 'Rappel (minutes avant échéance ; vide = aucun)', o.reminder || '', false, 'number') + `<p class="hint">${tr("À défaut d’heure, échéance à 9 h dans le fuseau du profil.")}</p>`; base += businessFields(k, o, m); if (k === 'offer')
        base += `<div class="row wrap"><button class="btn" type="button" data-a="offer-fetch">${tr("Récupérer depuis l’URL")}</button><button class="btn" type="button" data-a="offer-paste">${tr("Analyser le texte collé")}</button></div><p class="hint">${tr("Extraction indicative, à vérifier avant enregistrement.")}</p>`; if (k !== 'campaign')
        base += `<label>${tr("Étiquette principale")}<input name="tag" list="tag-choices" value="${esc(o.tag || '')}"><datalist id="tag-choices">${allTags().map(x => `<option value="${esc(x)}">`).join('')}</datalist></label>` + repeat('tags', 'Étiquettes complémentaires', o.tags); if (k === 'doc') {
        base += `<details class="directory-filters" open><summary>${tr("Associations complémentaires")}</summary><p class="hint">${tr("Le contexte principal est conservé. Un document peut être lié à plusieurs fiches de chaque type.")}</p>`;
        for (const [field, label] of [['companies', 'Entreprises'], ['offers', 'Annonces'], ['apps', 'Candidatures'], ['events', 'Échanges'], ['tasks', 'Actions']])
            base += ref(field, label, db[field], o[field] || [], false, true);
        base += `</details>`;
    } if (k === 'doc')
        base += `<label>Fichier ${m.id ? '(nouvelle version, facultatif)' : '*'}<input type="file" name="upload" ${m.id ? '' : 'required'}></label>`; return `<form id="edit-form" data-entity-form="${k}"><div class="entity-form-grid">${base}${prose ? `<div class="form-prose-grid">${prose}</div>` : ''}</div><div class="footer">${btn(tr('Annuler'), 'modal-close')}<button class="btn primary" type="submit">${ico('check')} ${tr('Enregistrer')}</button></div></form>`; }
    async function saveForm(form) { if (saveInProgress)
        return; let m = modal, k = m.formKind, fd = new FormData(form), prev = m.id ? get(collection[k], m.id) : null, o = {}; for (const [key, val] of fd.entries()) {
        if (typeof val === 'string')
            o[key] = val.trim();
    } ; for (const key of ['phones', 'emails', 'contacts', 'campaigns', 'tags'])
        if (form.elements.namedItem(key))
            o[key] = fd.getAll(key).map(v => String(v).trim()).filter(Boolean); if (k === 'person') {
        o.companies = fd.getAll('companies').filter(Boolean);
        Object.assign(o, coordinateFields(form));
    } if (k === 'doc')
        for (const key of ['companies', 'offers', 'apps', 'events', 'tasks'])
            if (form.elements.namedItem(key))
                o[key] = fd.getAll(key).map(String).filter(Boolean); if (prev)
        o.rev = draftStates.get(m)?.base ?? prev.rev; if (!prev && k === 'company') {
        const matches = db.companies.filter(c => c.state !== 'trash' && ((o.siren && c.siren.replace(/\s/g, '') === o.siren.replace(/\s/g, '')) || norm(c.name) === norm(o.name)));
        if (matches.length && !confirm('Doublon possible : ' + matches.map(c => c.name).join(', ') + ' — créer malgré tout ?'))
            return;
    } if (k === 'doc' && !m.id && !(fd.get('upload')?.size > 0)) {
        toast(tr('Fichier requis'));
        return;
    } saveInProgress = true; let submit = form.querySelector('button[type=submit]'); submit.disabled = true; try {
        let file = fd.get('upload');
        let result = k === 'doc' && file instanceof File && file.size ? await importDocumentFile(o, file, m.id) : await api(collection[k] + (m.id ? '/' + m.id : ''), m.id ? 'PATCH' : 'POST', o);
        try {
            await clearDraft(m);
        }
        catch (e) {
            toast(tr('Fiche enregistrée ; brouillon serveur à vérifier.'));
        }
        db = await api('snapshot');
        invalidateStatistics();
        modal = null;
        openWin(k, result.id);
        toast(tr('Enregistrement effectué'));
    }
    catch (e) {
        submit.disabled = false;
        if (e.status === 409 && m.id && draftStates.get(m)?.original)
            await compareRecordConflict(m, form, o).catch(onError);
        else
            onError(e);
    }
    finally {
        saveInProgress = false;
    } }
    async function updateStatus(id, status) { let a = get('apps', id); if (!a)
        return; try {
        await api('apps/' + id, 'PATCH', { rev: a.rev, status });
        await refreshData();
        toast(tr('Statut enregistré'));
    }
    catch (e) {
        onError(e);
        render();
    } }
    function recordActions(k, id) { const o = get(collection[k], id); if (!o)
        return ''; const absorbed = activeMerge(id); if (absorbed)
        return `<div class="record-actions">${btn(tr('Fiche conservée'), 'open:' + k + ':' + absorbed.keep, 'arrow')}${btn(tr('Versions originales'), 'history-record:' + k + ':' + id, 'time')}${btn(tr('Annuler la fusion'), 'relation-undo:' + absorbed.id, 'reset')}</div><p class="hint">${tr("Fiche absorbée, conservée pour l’historique.")}</p>`; let links = btn('Versions', 'history-record:' + k + ':' + id, 'time'); if ((k === 'company' || k === 'person') && o.state !== 'trash')
        links += btn(tr('Exporter la fiche'), 'record-export:' + k + ':' + id, 'folder'); if (o.state === 'active')
        links += btn(tr('Archiver'), 'record-state:' + k + ':' + id + ':archived', 'folder');
    else
        links += btn(tr('Restaurer'), 'record-state:' + k + ':' + id + ':active', 'reset'); if (o.state !== 'trash')
        links += btn(tr('Corbeille'), 'record-state:' + k + ':' + id + ':trash', 'close'); if (k !== 'company' && k !== 'person')
        links += ib('star', tr('Épingler'), 'pin:' + k + ':' + id); if ((k === 'company' || k === 'person') && o.state === 'active')
        links += btn(tr('Fusionner'), 'relation-merge:' + k + ':' + id, 'people'); for (const m of relationData.merges.filter(m => m.keep === id && !m.undone))
        links += btn(tr('Annuler la fusion'), 'relation-undo:' + m.id, 'reset'); return `<div class="record-actions">${links}</div><p class="record-tag">${tr("Révision")} ${o.rev} · ${esc(o.state)}</p>`; }
    function detailExtra(w) { let o = get(collection[w.kind], w.target); if (!o)
        return ''; let fields = textFields[w.kind] || []; return `<details style="margin-top:14px"><summary>${tr("Informations complémentaires")}</summary><dl class="detailgrid">${fields.filter(([k]) => o[k] && k !== 'notes' && k !== 'text').map(([k, l]) => `<dt>${esc(l)}</dt><dd>${esc(o[k])}</dd>`).join('')}</dl></details>`; }
    function docContent(w) { let d = get('docs', w.target); if (!d)
        return empty(tr('Document introuvable')); return header(d.name, d.kind, btn(tr('Modifier'), 'form:doc:' + d.id, 'edit')) + `<div class="pre rich-note">${richNote(d.notes || d.description || '')}</div><div class="rule"></div>${d.hash ? `<p>${esc(d.filename)} · ${Number(d.size || 0).toLocaleString('fr-FR')} octets · version ${d.fileRev}</p><p class="mono pre">SHA-256 : ${esc(d.hash)}</p><a class="file-link" href="api/v1/docs/${d.id}/file">${tr("Télécharger l’original")}</a><div class="row wrap" style="margin-top:8px">${btn(tr('Aperçu'), 'preview-file:' + d.id + ':' + d.fileRev, 'eye')}${btn(tr('Versions du fichier'), 'document-versions:' + d.id, 'time')}</div>` : empty(tr('Aucun fichier associé'))}`; }
    function oldStatistics() { let cards = ['companies', 'contacts', 'events', 'offers', 'apps', 'docs', 'campaigns'].map(k => `<div class="app-card"><small>${esc(tr(modules.find(m => m[0] === k)?.[1] || k))}</small><strong>${active(db[k]).length}</strong>${btn(tr('Consulter'), 'module:' + k, 'arrow')}</div>`); let sent = active(db.apps).filter(a => a.date && a.status !== 'Brouillon'); return header(tr('Statistiques'), tr('Indicateurs descriptifs — données enregistrées')) + `<div class="app-grid">${cards.join('')}</div><div class="rule"></div><h3>${tr("Candidatures par statut")}</h3>${statuses.map(st => `<div class="row" style="padding:5px"><span class="grow">${esc(st)}</span><b>${active(db.apps).filter(a => a.status === st).length}</b></div>`).join('')}<p class="hint">${sent.length} candidatures datées hors brouillon. Taux, délais et analyses comparatives non implémentés dans cette livraison.</p>`; }
    function settings(w) { return workspaceSettings(w); }
    function body(w) { if (['timeline', 'relations'].includes(w.kind) && w.target?.startsWith('view-')) {
        let view = namedView(w);
        if (!view)
            return empty(tr('Vue enregistrée supprimée'));
        if (!w.savedSeeded) {
            Object.assign(w, structuredClone(view.options));
            w.savedSeeded = true;
        }
    } if (w.kind === 'searchview')
        return advancedSearchContent(w); let b = ''; if (['companies', 'contacts', 'offers', 'apps', 'docs', 'campaigns', 'events'].includes(w.kind))
        return listContents(w); if (w.kind === 'statistics')
        return statistics(w); if (w.kind === 'settings')
        return settings(w); if (w.kind === 'archives')
        return archiveCenter(w); if (w.kind === 'agenda')
        return agendaContent(w); if (w.kind === 'notifications') {
        let today = new Date().toLocaleDateString('sv-SE');
        return header('Notifications', tr('Rappels internes persistants')) + reminderRows() + `<h3>${tr("Actions arrivées à échéance")}</h3>` + taskRows(active(db.tasks).filter(t => t.date && t.date <= today && !t.done && t.status !== 'Annulée'));
    } ; if (w.kind === 'campaign') {
        let c = get('campaigns', w.target);
        if (!c)
            return empty(tr('Campagne introuvable'));
        b = campaignDashboard(c);
    }
    else if (w.kind === 'doc')
        b = docContent(w);
    else if (w.kind === 'timeline' && get('campaigns', viewTarget(w)))
        b = header('Chronos', get('campaigns', viewTarget(w)).title) + businessChronos(w, sortEvents(campaignRecords('events', viewTarget(w))), false);
    else if (w.kind === 'timeline' && get('apps', viewTarget(w)))
        b = header('Chronos', get('apps', viewTarget(w)).title) + businessChronos(w, sortEvents(db.events.filter(e => e.app === viewTarget(w))), false);
    else if (w.kind === 'timeline' && get('offers', viewTarget(w)))
        b = header('Chronos', get('offers', viewTarget(w)).title) + businessChronos(w, sortEvents(db.events.filter(e => e.offer === viewTarget(w))), false);
    else if (w.kind === 'timeline' && pe(viewTarget(w)))
        b = header('Chronos', person(pe(viewTarget(w)))) + businessChronos(w, sortEvents(db.events.filter(e => e.contacts.includes(viewTarget(w)))), false);
    else if (w.kind === 'timeline')
        b = header(viewTarget(w) ? tr('Chronos de l’entreprise') : tr('Chronos général'), viewTarget(w) ? companyName(viewTarget(w)) : tr('Toutes les interactions'), btn(tr('Échange'), 'form:event::' + viewTarget(w), 'plus', 'primary')) + businessChronos(w, sortEvents(db.events.filter(e => e.state !== 'trash' && (!viewTarget(w) || e.company === viewTarget(w)))), true);
    else if (w.kind === 'relations')
        b = relationGraph(w);
    else
        b = v5Body(w); if (collection[w.kind] && w.target) {
        if (activeMerge(w.target))
            return header(tr('Fiche absorbée'), tr('Les versions originales restent accessibles.')) + recordActions(w.kind, w.target);
        return b + tagChips(get(collection[w.kind], w.target)) + businessDetail(w) + relationExtra(w) + documentAssociations(w) + detailExtra(w) + recordActions(w.kind, w.target);
    } return b; }
    let queryTimer = 0;
    function serverSearch(q) { clearTimeout(queryTimer); const seq = ++searchSequence; if (!q.trim() || q.startsWith('>'))
        return; queryTimer = setTimeout(async () => { try {
        const results = await api('search?q=' + encodeURIComponent(q));
        if (seq !== searchSequence || modal?.kind !== 'search' || modal.q !== q)
            return;
        let el = $('#search-results');
        if (el) {
            const local = allResults(q);
            const rows = results.map(o => [singular[o.entityKind], o.id, o.name || o.title || person(o), o.matchFileRev ? `Version ${o.matchFileRev} · ${o.matchSnippet || ''}` : companyName(o.company), o]);
            const seen = new Set(rows.map(r => r[1]));
            for (const row of local)
                if (!seen.has(row[1]))
                    rows.push(row);
            el.innerHTML = rows.map(([k, id, t, s, o]) => `<button class="command-result" data-a="${o?.matchFileRev ? 'search-doc:' + id + ':' + Number(o.matchFileRev) : openAction(k, id)}">${ico(kinds[k])}<span class="grow"><b>${esc(t)}</b><small>${esc(s)}</small></span><small>${esc(labels[k])}</small></button>`).join('') || empty(tr('Aucun résultat'));
        }
    }
    catch (e) {
        if (seq === searchSequence)
            onError(e);
    } }, 200); }
    document.addEventListener('input', e => { if (e.target.id === 'global-search')
        serverSearch(e.target.value); });
    function allResults(q) { let a = v5AllResults(q); for (let c of db.campaigns) {
        if (match(c, q))
            a.push(['campaign', c.id, c.title, c.status, c]);
    } ; return a.filter(x => x[4]?.state !== 'trash'); }
    async function action(s, el) { let [a, b, c, d] = s.split(':'); if (await workspaceAction(a, b, c, d, el))
        return; if (a === 'activity-history') {
        activityPanel().catch(onError);
        return;
    } if (modal?.kind === 'search' && ['open', 'search-doc'].includes(a))
        recordSearch(modal.q); if (await namedViewAction(a, b, c, d))
        return; if (await completionAction(a, b, c, d, el))
        return; if (await advancedAction(a, b, c, d))
        return; if (await reportAction(a, b, c, d))
        return; if (await businessAction(a, b, c, d, el))
        return; if (await relationAction(a, b, c, d, el))
        return; if (a === 'search-doc') {
        modal = null;
        openWin('doc', b);
        previewFile(b, c).catch(onError);
        return;
    } if (a === 'preview-file') {
        previewFile(b, c).catch(onError);
        return;
    } if (a === 'document-versions') {
        documentVersions(b).catch(onError);
        return;
    } if (a === 'reminder-action') {
        try {
            await api('reminders/action', 'POST', { id: b, action: c, minutes: Number(d || 0) });
            await refreshData();
        }
        catch (e) {
            onError(e);
        }
        return;
    } if (a === 'lock-now') {
        try {
            await api('logout', 'POST', {});
            location.reload();
        }
        catch (e) {
            onError(e);
        }
        return;
    } if (a === 'notification-settings') {
        notificationSettings().catch(onError);
        return;
    } if (a === 'security-panel') {
        securityPanel().catch(onError);
        return;
    } if (a === 'export-plain') {
        if (confirm(tr('Cette archive ZIP contient des données personnelles non chiffrées. Continuer ?'))) {
            let link = document.createElement('a');
            link.href = apiBase + 'export';
            link.download = 'Corpodex_portabilite.zip';
            link.click();
        }
        return;
    } if (a === 'export-encrypted') {
        encryptedExport();
        return;
    } if (a === 'restore-archive') {
        restoreArchive().catch(onError);
        return;
    } if (a === 'offer-fetch') {
        fetchOffer(el);
        return;
    } if (a === 'offer-paste') {
        pasteOffer(el);
        return;
    } if (a === 'rebuild-index') {
        if (confirm(tr('Reconstruire l’index de recherche ?'))) {
            try {
                await api('integrity/rebuild-index', 'POST', {});
                toast(tr('Index reconstruit'));
            }
            catch (e) {
                onError(e);
            }
        }
        return;
    } if (['reset-demo', 'reset-confirm', 'new-space', 'move-space', 'transfer', 'space', 'group', 'merge', 'design', 'prev', 'next'].includes(a))
        return; if (a === 'logout') {
        try {
            await savePreferences();
            await api('logout', 'POST', {});
            location.reload();
        }
        catch (e) {
            onError(e);
        }
        return;
    } if (a === 'tasktoggle') {
        let t = get('tasks', b);
        if (t) {
            if (!t.done) {
                completeTaskDialog(t);
                return;
            }
            try {
                await api('tasks/' + b, 'PATCH', { rev: t.rev, status: 'À faire' });
                await refreshData();
            }
            catch (e) {
                onError(e);
            }
        }
        return;
    } if (a === 'record-state') {
        let o = get(collection[b], c);
        if (!o)
            return;
        if (d === 'trash' && !confirm(tr('Placer cet élément dans la corbeille ?')))
            return;
        try {
            await api(collection[b] + '/' + c + '/state', 'PATCH', { rev: o.rev, state: d });
            await refreshData();
            toast(tr('État enregistré'));
        }
        catch (e) {
            onError(e);
        }
        return;
    } if (a === 'history-record') {
        try {
            let v = await api(collection[b] + '/' + c + '/versions');
            let w = front();
            if (w) {
                let body = windowNode(w.id)?.querySelector('.winbody');
                let e = document.createElement('section');
                e.innerHTML = '<h3>Versions enregistrées</h3>' + v.map(x => `<details><summary>${tr("Révision")} ${x.rev} · ${esc(x.updated)}</summary><pre class="pre">${esc(JSON.stringify(x, null, 2))}</pre></details>`).join('');
                body.append(e);
                e.scrollIntoView({ block: 'start' });
            }
        }
        catch (e) {
            onError(e);
        }
        return;
    } if (a === 'integrity' || a === 'journal') {
        try {
            await (a === 'integrity' ? diagnosticPanel() : journalPanel());
        }
        catch (e) {
            onError(e);
        }
        return;
    } v5Action(s, el); if (a === 'modal-close' && pendingData)
        refreshData(); }
    document.addEventListener('change', e => { let k = e.target.dataset.pref; if (k) {
        if (k === 'journalRetentionDays' && e.target.value !== '0' && !confirm(tr('Supprimer automatiquement les anciennes entrées du journal technique ? Les versions métier seront conservées.'))) {
            render();
            return;
        }
        preferences[k] = e.target.type === 'checkbox' ? e.target.checked : ['timezone', 'language', 'themeMode', 'density', 'backgroundMode', 'accent', 'backgroundColor', 'backgroundColor2', 'dateFormat', 'weekStart', 'defaultCurrency', 'chronoIdleDays', 'integrityFrequency', 'journalRetentionDays'].includes(k) ? e.target.value.trim() : Number(e.target.value);
        render();
    } });
    document.addEventListener('dragstart', e => { let a = e.target.closest('[data-app]'); if (a)
        e.dataTransfer.setData('text/plain', a.dataset.app); });
    document.addEventListener('dragover', e => { if (e.target.closest('[data-status]'))
        e.preventDefault(); });
    document.addEventListener('drop', e => { let t = e.target.closest('[data-status]'); if (t) {
        e.preventDefault();
        updateStatus(e.dataTransfer.getData('text/plain'), t.dataset.status);
    } });
    document.addEventListener('pointerup', () => queuePrefs());
    document.addEventListener('scroll', e => { if (e.target.classList?.contains('winbody')) {
        rememberScroll();
        queuePrefs();
    } }, true);
    // dev.2: dedicated native dialogs, no credentials stored in browser preferences.
    function labDialog(title, content) { const previous = document.querySelector('#lab-dialog'); if (previous) {
        previous.close();
        previous.remove();
    } const d = document.createElement('dialog'); d.id = 'lab-dialog'; d.className = 'lab-dialog'; d.innerHTML = `<div class="lab-head"><h2>${esc(title)}</h2><button type="button" class="lab-close" aria-label="${tr("Fermer")}">×</button></div><div class="lab-content">${content}<p class="lab-error" role="alert"></p></div>`; if ([...d.querySelectorAll('form')].some(f => f.querySelectorAll('input:not([type=hidden]),select,textarea').length >= 4 && !f.querySelector('input[type=password]')))
        d.classList.add('wide-form-dialog'); document.body.append(d); d.querySelector('.lab-close').onclick = () => d.close(); d.addEventListener('close', () => d.remove()); d.addEventListener('click', e => e.stopPropagation()); d.addEventListener('keydown', e => e.stopPropagation()); d.showModal(); return d; }
    function labForm(d, handler) { let f = d.querySelector('form'); f.addEventListener('submit', async (e) => { e.preventDefault(); e.stopPropagation(); const b = f.querySelector('button[type=submit]'); b.disabled = true; const msg = d.querySelector('.lab-error'); msg.textContent = ''; try {
        await handler(new FormData(f), f);
    }
    catch (e) {
        if (msg.isConnected)
            msg.textContent = tr(e.message || String(e));
    }
    finally {
        b.disabled = false;
    } }); }
    async function securityPanel() { let cfg = await api('security'), sessions = await api('sessions'); const d = labDialog(tr('Sécurité du compte'), `<p>Authentification indépendante · ${cfg.totp ? 'TOTP actif' : 'TOTP désactivé'}</p>${cfg.totp ? `<p>${Number(cfg.recoveryRemaining)} codes de récupération disponibles.</p><button class="lab-btn" id="totp-disable">${tr("Désactiver le TOTP")}</button>` : '<button class="lab-btn" id="totp-enable">Configurer le TOTP</button>'}<h3>Sessions</h3>${sessions.map(x => `<div class="lab-session"><div><b>${x.current ? 'Session actuelle' : 'Autre session'}</b><small>Ouverte : ${esc(new Date(x.created).toLocaleString('fr-FR'))}<br>Dernier accès : ${esc(new Date(x.last).toLocaleString('fr-FR'))}</small></div><button class="lab-btn" type="button" data-revoke="${esc(x.id)}">${tr("Révoquer")}</button></div>`).join('')}<p class="lab-hint">Les sessions expirent après 30 minutes sans requête ou 12 heures au maximum. Le verrouillage manuel impose une nouvelle connexion.</p>`); d.querySelector('#totp-enable')?.addEventListener('click', () => totpStart()); d.querySelector('#totp-disable')?.addEventListener('click', () => totpDisable()); d.querySelectorAll('[data-revoke]').forEach(b => b.onclick = async () => { if (!confirm(tr('Révoquer cette session ?')))
        return; try {
        await api('sessions/revoke', 'POST', { id: b.dataset.revoke });
        if (sessions.find(x => x.id === b.dataset.revoke)?.current) {
            location.reload();
            return;
        }
        ;
        d.close();
        securityPanel().catch(onError);
    }
    catch (e) {
        d.querySelector('.lab-error').textContent = e.message;
    } }); }
    function passwordField(label = 'Mot de passe Corpodex') { return `<label>${label}<input type="password" name="password" autocomplete="current-password" required minlength="12" maxlength="256"></label>`; }
    function totpStart() { let d = labDialog(tr('Configurer la double authentification'), `<p>${tr("Prépare ton application d’authentification. Aucun service externe ne sera appelé.")}</p><form>${passwordField()}<button type="submit" class="lab-btn">${tr("Générer le secret")}</button></form>`); labForm(d, async (fd) => { const x = await api('security/totp/start', 'POST', { password: fd.get('password') }); d.close(); totpConfirm(x); }); }
    function totpConfirm(x) { const d = labDialog(tr('Confirmer le TOTP'), `<p>${tr('Dans ton application d’authentification, crée un compte Corpodex avec la clé ci-dessous (SHA-1, 6 chiffres, 30 secondes).')}</p><code class="lab-secret">${esc(x.secret)}</code><form>${passwordField()}<label>${tr("Code à six chiffres")}<input name="code" inputmode="numeric" autocomplete="one-time-code" pattern="[0-9]{6}" required maxlength="6"></label><button type="submit" class="lab-btn">${tr("Activer")}</button></form>`); labForm(d, async (fd) => { let v = await api('security/totp/confirm', 'POST', Object.fromEntries(fd)); d.close(); let c = labDialog(tr('Codes de récupération'), `<p>Conserve ces dix codes dans un emplacement sûr. Ils ne seront plus affichés. Chaque code ne fonctionne qu’une fois.</p><pre class="lab-secret">${v.codes.map(esc).join('\n')}</pre><button type="button" class="lab-btn" id="saved-codes">${tr("J’ai conservé les codes")}</button>`); c.querySelector('#saved-codes').onclick = () => c.close(); }); }
    function totpDisable() { const d = labDialog(tr('Désactiver le TOTP'), `<p>${tr("Cette opération invalide les autres sessions et les codes de récupération.")}</p><form>${passwordField()}<label>${tr("Code TOTP ou code de récupération")}<input name="code" required maxlength="26" autocomplete="one-time-code"></label><button class="lab-btn" type="submit">${tr("Désactiver")}</button></form>`); labForm(d, async (fd) => { await api('security/totp/disable', 'POST', Object.fromEntries(fd)); d.close(); toast(tr('TOTP désactivé')); }); }
    function encryptedExport() { const d = labDialog(tr('Exporter une archive chiffrée'), `<p>Le format .cdx protège le ZIP par AES-GCM et Argon2id. Conserve le mot de passe : il ne peut pas être récupéré.</p><form><label>${tr("Mot de passe de l’archive")}<input name="password" type="password" required minlength="12" maxlength="256" autocomplete="new-password"></label><label>${tr("Confirmer")}<input name="confirmation" type="password" required minlength="12" maxlength="256" autocomplete="new-password"></label><button class="lab-btn" type="submit">${tr("Générer et télécharger")}</button></form>`); labForm(d, async (fd) => { if (fd.get('password') !== fd.get('confirmation'))
        throw Error('Les mots de passe diffèrent'); const r = await fetch(apiBase + 'export', { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrf }, credentials: 'same-origin', cache: 'no-store', body: JSON.stringify({ password: fd.get('password') }) }); if (!r.ok)
        throw Error((await r.json()).error || 'Export refusé'); let u = URL.createObjectURL(await r.blob()), a = document.createElement('a'); a.href = u; a.download = 'Corpodex_portabilite.cdx'; a.click(); setTimeout(() => URL.revokeObjectURL(u), 1000); d.close(); toast(tr('Archive chiffrée téléchargée')); }); }
    async function restoreArchive() { const x = await api('restore/challenge', 'POST', {}); const d = labDialog(tr('Restaurer une archive Corpodex'), `<p>Uniquement dans une instance vide. Le compte propriétaire actuel et ses réglages de sécurité sont conservés. Les préférences du Bureau sont remplacées.</p><form><label>${tr("Archive ZIP ou CDX")}<input type="file" name="archive" accept=".zip,.cdx" required></label><label>Mot de passe de l’archive (si CDX)<input type="password" name="password" maxlength="256" autocomplete="off"></label><label>Recopie le mot ${esc(x.word)}<input name="word" required autocomplete="off"></label><button type="submit" class="lab-btn">${tr("Vérifier et restaurer")}</button></form>`); labForm(d, async (fd) => { if (fd.get('word') !== x.word)
        throw Error('Mot de confirmation incorrect'); fd.delete('word'); const r = await fetch(apiBase + 'restore', { method: 'POST', headers: { 'X-CSRF-Token': csrf, 'X-Confirmation': x.word }, credentials: 'same-origin', cache: 'no-store', body: fd }); let o = await r.json(); if (!r.ok)
        throw Error((o.error || 'Restauration refusée') + ' — Fermer et rouvrir ce dialogue pour un nouvel essai.'); d.close(); location.reload(); }); }
    async function fetchOffer(el) { const f = el.closest('form'); if (!f)
        return; const u = f.elements.namedItem('url').value.trim(); if (!u) {
        toast(tr('Indique l’adresse de l’annonce'));
        return;
    } ; if (!confirm(tr('Récupérer la page publique et préremplir les champs disponibles ? Les champs non vides concernés seront remplacés.')))
        return; el.disabled = true; try {
        const x = await api('acquisition', 'POST', { url: u });
        if (!f.isConnected)
            return;
        for (const [k, v] of Object.entries(x)) {
            const field = f.elements.namedItem(k);
            if (field && typeof v === 'string' && v)
                field.value = v;
        }
        ;
        const company = f.elements.namedItem('company');
        if (company && !company.value && x.companyHint) {
            const matches = db.companies.filter(c => c.state !== 'trash' && norm(c.name) === norm(x.companyHint));
            if (matches.length === 1)
                company.value = matches[0].id;
        }
        ;
        toast('Données proposées : vérifie la fiche avant enregistrement' + (x.companyHint ? ' · ' + x.companyHint : ''));
    }
    catch (e) {
        onError(e);
    }
    finally {
        el.disabled = false;
    } }
    function offerPasteFields(text) {
        // Only explicit label/value lines and a URL, never invent a salary, date or company.
        const out = {}, labels = { intitule: 'title', poste: 'title', titre: 'title', title: 'title', 'job title': 'title', lieu: 'location', localisation: 'location', location: 'location', ville: 'location', contrat: 'contract', 'type de contrat': 'contract', contract: 'contract', 'employment type': 'contract', reference: 'ref', ref: 'ref', 'job reference': 'ref', source: 'source', 'date de publication': 'date', publication: 'date', 'date posted': 'date', 'date limite': 'deadline', 'date de cloture': 'deadline', deadline: 'deadline', entreprise: 'companyHint', company: 'companyHint', employeur: 'companyHint', remuneration: 'salary', salaire: 'salary', salary: 'salary', devise: 'currency', currency: 'currency', teletravail: 'remote', remote: 'remote', 'temps de travail': 'workingTime', 'working time': 'workingTime' };
        const dateValue = x => { let m = x.match(/^(\d{4})-(\d{2})-(\d{2})$/) || x.match(/^(\d{2})[/.](\d{2})[/.](\d{4})$/); if (!m)
            return ''; let d = m[1].length === 4 ? `${m[1]}-${m[2]}-${m[3]}` : `${m[3]}-${m[2]}-${m[1]}`; let v = new Date(d + 'T00:00:00Z'); return !isNaN(v) && v.toISOString().slice(0, 10) === d ? d : ''; };
        for (const line of text.split(/\r?\n/).slice(0, 500)) {
            const m = line.match(/^\s*([^:]{1,60})\s*:\s*(.{1,4096})$/);
            if (!m)
                continue;
            const label = norm(m[1].trim());
            if (!Object.hasOwn(labels, label))
                continue;
            const key = labels[label];
            if (!key || out[key])
                continue;
            let value = m[2].trim();
            if (key === 'date' || key === 'deadline')
                value = dateValue(value);
            if (key === 'currency' && !/^[A-Z]{3}$/.test(value))
                continue;
            if (value)
                out[key] = value.slice(0, key === 'title' ? 200 : 4096);
        }
        if (!out.title)
            out.title = text.split(/\r?\n/).find(x => x.trim())?.trim().slice(0, 200) || '';
        let u = text.match(/https?:\/\/[^\s<>"']+/i);
        if (u) {
            try {
                let x = new URL(u[0].replace(/[.,;)]+$/, ''));
                if (!x.username && !x.password)
                    out.url = x.href;
            }
            catch { }
        }
        return out;
    }
    function pasteOffer(el) { const f = el.closest('form'); if (!f)
        return; let text = f.elements.namedItem('text').value.trim(); if (!text) {
        toast(tr('Colle d’abord le texte intégral'));
        return;
    } ; let fields = offerPasteFields(text), count = 0; for (const [k, v] of Object.entries(fields)) {
        const input = f.elements.namedItem(k);
        if (input && !input.value && v) {
            input.value = v;
            input.dispatchEvent(new Event('input', { bubbles: true }));
            count++;
        }
    } let company = f.elements.namedItem('company'); if (company && !company.value && fields.companyHint) {
        const matches = db.companies.filter(c => c.state === 'active' && norm(c.name) === norm(fields.companyHint));
        if (matches.length === 1) {
            company.value = matches[0].id;
            company.dispatchEvent(new Event('change', { bubbles: true }));
            count++;
        }
    } toast(tr('Préremplissage local indicatif. Le texte intégral reste inchangé.') + ' · ' + count); }
    function reminderRows() { const a = reminderNotices.filter(n => !n.obsolete); return a.map(n => `<div class="app-card" style="margin-bottom:8px"><b>${esc(n.title)}</b><p>Échéance : ${esc(new Date(n.due).toLocaleString('fr-FR'))}</p><small>${n.snoozeUntil ? 'Reporté au ' + esc(new Date(n.snoozeUntil).toLocaleString('fr-FR')) : n.readAt ? 'Lu' : 'Non lu'}</small><div class="row wrap">${btn(tr('Ouvrir'), 'form:task:' + n.task, 'calendar')}${btn(n.readAt ? 'Marquer non lu' : 'Marquer lu', 'reminder-action:' + n.id + ':' + (n.readAt ? 'unread' : 'read'), 'check')}${btn(tr('Reporter 15 min'), 'reminder-action:' + n.id + ':snooze:15', 'time')}</div></div>`).join('') || empty(tr('Aucun rappel interne')); }
    // dev.3: business relationships and immutable transmission ledger.
    async function refreshRelations() { try {
        const x = await api('relations');
        if (Array.isArray(x.companies) && Array.isArray(x.transmissions) && Array.isArray(x.merges))
            relationData = x;
    }
    catch (e) {
        onError(e);
    } }
    function activeMerge(id) { return relationData.merges.find(m => m.absorb === id && !m.undone); }
    function labelRecord(k, id) { let o = get(k, id); return o ? (o.name || o.title || person(o)) : id; }
    function relationExtra(w) { let id = w.target; if (w.kind === 'company') {
        const r = relationData.companies.filter(v => v.from === id || v.to === id);
        return `<div class="rule"></div><h3>${tr("Relations interentreprises")}</h3>${btn(tr('Ajouter une relation'), 'relation-company:' + id, 'plus')}${r.map(v => `<div class="lab-session"><div><b>${esc(v.type)}</b><small>${esc(labelRecord('companies', v.from))} → ${esc(labelRecord('companies', v.to))}</small></div><div class="row">${btn(tr('Fiche'), 'open:company:' + (v.from === id ? v.to : v.from), 'arrow')}${btn(tr('Retirer'), 'relation-remove:' + v.id, 'close')}</div></div>`).join('') || empty(tr('Aucune relation déclarée'))}`;
    } ; if (w.kind === 'person') {
        const p = pe(id);
        let hist = [...new Set(db.events.filter(e => e.state !== 'trash' && e.company && e.contacts.includes(id) && !p.companies.includes(e.company)).map(e => e.company))];
        return `<div class="rule"></div><h3>${tr("Entreprises liées par des échanges historiques")}</h3>${hist.map(c => btn(labelRecord('companies', c), 'open:company:' + c, 'building')).join('') || empty(tr('Aucune relation historique distincte'))}${btn('Constellation', 'open:relations:' + id, 'graph')}`;
    } ; if (w.kind === 'app' || w.kind === 'doc') {
        let rows = relationData.transmissions.filter(t => w.kind === 'app' ? t.app === id : t.doc === id);
        return `<div class="rule"></div><h3>${tr("Documents effectivement transmis")}</h3>${w.kind === 'app' ? btn(tr('Déclarer une transmission'), 'relation-transmit:' + id, 'plus') : ''}${rows.map(t => `<div class="lab-session"><div><b>${esc(labelRecord(w.kind === 'app' ? 'docs' : 'apps', w.kind === 'app' ? t.doc : t.app))}</b><small>${esc(t.date)} · version ${Number(t.fileRev)}</small></div><a class="file-link" href="api/v1/docs/${esc(t.doc)}/file?version=${Number(t.fileRev)}">${tr("Original transmis")}</a>${btn(tr('Événement'), 'open:event:' + t.event, 'time')}</div>`).join('') || empty(tr('Aucune transmission déclarée'))}`;
    } ; return ''; }
    function newCompanyRelation(id) { let cs = active(db.companies).filter(c => c.id !== id); const d = labDialog(tr('Déclarer une relation interentreprises'), `<form><p>Relation dirigée : ${esc(labelRecord('companies', id))} → entreprise choisie.</p><label>${tr("Entreprise cible")}<select name="to" required><option value="">${tr("Choisir")}</option>${cs.map(c => `<option value="${esc(c.id)}">${esc(c.name)}</option>`).join('')}</select></label><label>${tr("Nature de la relation")}<input name="type" required maxlength="200" list="relation-types" placeholder="Filiale, fournisseur…"><datalist id="relation-types">${catalogNames('relationTypes').map(x => `<option value="${esc(x)}">`).join('')}</datalist></label><label><input type="checkbox" name="reverse"> ${tr("Inverser le sens")}</label><button class="lab-btn" type="submit">${tr("Enregistrer")}</button></form>`); labForm(d, async (fd) => { const target = fd.get('to'); await api('relations/company', 'POST', { from: fd.has('reverse') ? target : id, to: fd.has('reverse') ? id : target, type: fd.get('type') }); d.close(); await refreshData(); toast(tr('Relation enregistrée')); }); }
    function transmitDialog(id) { const docs = active(db.docs).filter(d => d.fileRev); const d = labDialog(tr('Déclarer une transmission'), `<form><p>Cette opération conserve une version précise du document et ajoute un événement à Chronos. Elle n’envoie aucun message.</p><label>Document<select name="doc" required><option value="">${tr("Choisir")}</option>${docs.map(x => `<option value="${esc(x.id)}">${esc(x.name)}</option>`).join('')}</select></label><label>Version<select name="fileRev" required disabled><option value="">${tr("Choisir un document")}</option></select></label><label>${tr("Date réelle de transmission")}<input type="date" name="date" required value="${new Date().toLocaleDateString('sv-SE')}"></label><button class="lab-btn" type="submit">${tr("Déclarer")}</button></form>`); let f = d.querySelector('form'), doc = f.elements.doc, vers = f.elements.fileRev; doc.onchange = async () => { const id = doc.value; vers.disabled = true; vers.innerHTML = '<option value="">Chargement…</option>'; if (!id)
        return; try {
        const v = await api('docs/' + id + '/versions');
        if (doc.value !== id)
            return;
        const seen = new Set(), a = v.filter(x => x.fileRev && !seen.has(x.fileRev) && seen.add(x.fileRev));
        vers.innerHTML = '<option value="">Choisir</option>' + a.map(x => `<option value="${Number(x.fileRev)}">Version ${Number(x.fileRev)} — ${esc(x.filename)}</option>`).join('');
        vers.disabled = false;
    }
    catch (e) {
        d.querySelector('.lab-error').textContent = e.message;
    } }; labForm(d, async (fd) => { if (!fd.get('fileRev'))
        throw Error('Choisir la version exacte'); await api('relations/transmit', 'POST', { app: id, doc: fd.get('doc'), fileRev: Number(fd.get('fileRev')), date: fd.get('date') }); d.close(); await refreshData(); toast(tr('Transmission historisée')); }); }
    function mergeSelect(k, id, other = '') { const kind = collection[k]; const a = get(kind, id); if (!a)
        return; const available = active(db[kind]).filter(x => x.id !== id); const d = labDialog(tr('Fusionner deux fiches'), `<form><p>Fiche conservée : <b>${esc(labelRecord(kind, id))}</b>. La fiche absorbée demeure consultable et la fusion peut être annulée tant que les dépendances restent inchangées.</p><label>${tr("Fiche à absorber")}<select name="absorb" required><option value="">${tr("Choisir")}</option>${available.map(x => `<option value="${esc(x.id)}" ${x.id === other ? 'selected' : ''}>${esc(labelRecord(kind, x.id))}</option>`).join('')}</select></label><div id="merge-fields"></div><button class="lab-btn" type="submit">${tr("Confirmer la fusion")}</button></form>`); const f = d.querySelector('form'), select = f.elements.absorb, zone = d.querySelector('#merge-fields'); let compared = null; const show = () => { const b = get(kind, select.value); compared = b ? structuredClone(b) : null; if (!b) {
        zone.textContent = '';
        return;
    } const fields = (textFields[k] || []).map(([field, label]) => ({ field, label })); if (!fields.some(x => x.field === 'tag'))
        fields.push({ field: 'tag', label: 'Catégorie' }); if (k === 'person')
        fields.push({ field: 'companies', label: 'Entreprise actuelle' }); zone.innerHTML = fields.filter(({ field }) => field !== 'notes' && a[field] && b[field] && String(a[field]) !== String(b[field]) && (!Array.isArray(a[field]) || field === 'companies' && a[field].length && b[field].length)).map(({ field, label }) => `<label>${esc(label)}<select name="choice_${esc(field)}" required><option value="">${tr("Choisir la valeur")}</option><option value="keep">${esc(field === 'companies' ? labelRecord('companies', a[field][0]) : a[field])}</option><option value="absorb">${esc(field === 'companies' ? labelRecord('companies', b[field][0]) : b[field])}</option></select></label>`).join('') + '<p class="hint">Les champs vides sont complétés, les notes réunies, les coordonnées multiples et étiquettes dédupliquées.</p>'; }; select.onchange = show; show(); labForm(d, async (fd) => { const b = compared; if (!b || b.id !== fd.get('absorb'))
        throw Error('Fiche absente ou comparaison non actualisée'); const choices = {}; for (const [key, val] of fd)
        if (key.startsWith('choice_'))
            choices[key.slice(7)] = val; if (!confirm(tr('Fusionner les fiches et transférer leurs dépendances ?')))
        return; await api('relations/merge', 'POST', { kind, keep: id, absorb: b.id, keepRev: a.rev, absorbRev: b.rev, choices }); d.close(); await refreshData(); toast(tr('Fusion enregistrée')); }); }
    async function duplicatesPanel(kind = 'companies') { const rows = await api('duplicates?kind=' + kind); const d = labDialog(tr('Doublons potentiels'), `<label>${tr("Répertoire")}<select id="duplicate-kind"><option value="companies" ${kind === 'companies' ? 'selected' : ''}>${tr("Entreprises")}</option><option value="contacts" ${kind === 'contacts' ? 'selected' : ''}>Contacts</option></select></label><p>${tr("Rapprochements indicatifs, jamais fusionnés automatiquement.")}</p>${rows.map(r => `<div class="lab-session"><div><b>${esc(labelRecord(kind, r.a))}</b><small>${esc(labelRecord(kind, r.b))} · ${esc(r.reasons.join(', '))}</small></div><button type="button" class="lab-btn" data-merge-a="${esc(r.a)}" data-merge-b="${esc(r.b)}">${tr("Comparer")}</button></div>`).join('') || empty(tr('Aucun doublon détecté'))}`); d.querySelector('#duplicate-kind').onchange = e => duplicatesPanel(e.target.value).catch(onError); d.querySelectorAll('[data-merge-a]').forEach(x => x.onclick = () => mergeSelect(kind === 'companies' ? 'company' : 'person', x.dataset.mergeA, x.dataset.mergeB)); }
    async function relationAction(a, b, c, d, el) { try {
        if (a === 'relation-company') {
            newCompanyRelation(b);
            return true;
        }
        if (a === 'relation-transmit') {
            transmitDialog(b);
            return true;
        }
        if (a === 'relation-merge') {
            mergeSelect(b, c);
            return true;
        }
        if (a === 'relation-duplicates') {
            await duplicatesPanel();
            return true;
        }
        if (a === 'relation-remove') {
            if (confirm(tr('Retirer cette relation déclarée ?'))) {
                await api('relations/remove', 'POST', { id: b });
                await refreshData();
            }
            return true;
        }
        if (a === 'relation-undo') {
            if (confirm(tr('Annuler cette fusion si aucune dépendance nouvelle ne s’y oppose ?'))) {
                await api('relations/undo', 'POST', { id: b });
                await refreshData();
                toast(tr('Fusion annulée'));
            }
            return true;
        }
        if (['graph-page', 'graph-link-page', 'graph-jump'].includes(a)) {
            let w = wins().find(w => w.id === b);
            if (w) {
                if (a === 'graph-jump') {
                    w.selected = c;
                    w.graphJump = c;
                    w.graphLinkPage = '1';
                    w.panX = 0;
                    w.panY = 0;
                    w.zoom = 1;
                }
                else if (a === 'graph-link-page')
                    w.graphLinkPage = c;
                else {
                    w.graphPage = c;
                    w.graphLinkPage = '1';
                    w.panX = 0;
                    w.panY = 0;
                    w.zoom = 1;
                }
                render();
            }
            return true;
        }
        if (a === 'graph-option') {
            let w = wins().find(w => w.id === b);
            if (w) {
                if (c === 'graphLayout') {
                    w.graphNodes = {};
                    w.panX = 0;
                    w.panY = 0;
                    w.zoom = 1;
                }
                w[c] = d;
                w.graphPage = '1';
                w.graphLinkPage = '1';
                render();
            }
            return true;
        }
        if (a === 'graph-layout-reset') {
            let w = wins().find(x => x.id === b);
            if (w) {
                w.graphNodes = {};
                w.panX = 0;
                w.panY = 0;
                w.zoom = 1;
                render();
            }
            return true;
        }
        if (a === 'chrono-nav') {
            let w = wins().find(x => x.id === b);
            if (w) {
                chronoNavigate(w, c);
                render();
            }
            return true;
        }
        if (a === 'chrono-clear') {
            let w = wins().find(x => x.id === b);
            if (w) {
                for (const k of ['chronoFrom', 'chronoTo', 'chronoOrigin', 'scope', 'type', 'chronoScale', 'chronoAnchor', 'chronoTag', 'chronoArchived', 'chronoCompanies', 'chronoContacts', 'chronoOffers', 'chronoApps', 'filter'])
                    w[k] = '';
                render();
            }
            return true;
        }
        if (a === 'chrono-cluster') {
            openChronoGroup(b, c);
            return true;
        }
        if (a === 'chrono-selection') {
            let w = getActual(b);
            if (w)
                chronoSelectionDialog(w);
            return true;
        }
        if (a === 'chrono-option') {
            let w = wins().find(w => w.id === b);
            if (w) {
                w[c] = d;
                render();
            }
            return true;
        }
    }
    catch (e) {
        onError(e);
        return true;
    } return false; }
    // Layered graph: no inferred person-to-person relationship. Historical edges
    // exist only where an explicitly recorded event names both company and contact.
    function relationGraph(w) {
        const mode = w.graphLayer || 'all', depth = w.graphDepth === 'all' ? Infinity : Number(w.graphDepth || '1');
        const valid = o => o.state !== 'trash' && !activeMerge(o.id) && (w.graphArchived === 'yes' || o.state !== 'archived');
        const scopeCampaign = get('campaigns', viewTarget(w)), members = scopeCampaign ? campaignMembers(scopeCampaign.id) : null;
        const cs = db.companies.filter(o => valid(o) && (!members || members.companies.has(o.id))), ps = db.contacts.filter(o => valid(o) && (!members || members.contacts.has(o.id)));
        const names = new Map([...cs.map(c => [c.id, { id: c.id, k: 'company', label: c.name }]), ...ps.map(p => [p.id, { id: p.id, k: 'person', label: person(p) }])]);
        let edges = [], seen = new Set();
        const put = (a, b, t, label) => { if (!names.has(a) || !names.has(b) || a === b)
            return; const key = a + '/' + b + '/' + t + '/' + label; if (!seen.has(key)) {
            seen.add(key);
            edges.push({ a, b, t, label });
        } };
        if (mode === 'all' || mode === 'current')
            for (const p of ps)
                for (const c of p.companies)
                    put(c, p.id, 'current', 'Rattachement actuel');
        if (mode === 'all' || mode === 'history')
            for (const e of db.events.filter(e => e.state !== 'trash' && e.company))
                for (const id of e.contacts || []) {
                    const p = pe(id);
                    if (p && !p.companies.includes(e.company))
                        put(e.company, id, 'history', 'Échange enregistré : ' + e.date);
                }
        ;
        if (mode === 'all' || mode === 'companies')
            for (const r of relationData.companies)
                put(r.from, r.to, 'companies', r.type);
        // Collapse historical edges between the same endpoints into one line.
        const h = new Map();
        edges = edges.filter(e => { if (e.t !== 'history')
            return true; const k = e.a + '/' + e.b; if (h.has(k)) {
            const edge = h.get(k);
            edge.count = (edge.count || 1) + 1;
            edge.label = edge.count + ' échanges historiques enregistrés';
            return false;
        } h.set(k, e); return true; });
        let ids = new Set(names.keys());
        if (viewTarget(w) && names.has(viewTarget(w))) {
            let adj = new Map();
            for (const e of edges) {
                if (!adj.has(e.a))
                    adj.set(e.a, []);
                if (!adj.has(e.b))
                    adj.set(e.b, []);
                adj.get(e.a).push(e.b);
                adj.get(e.b).push(e.a);
            }
            ids = new Set([viewTarget(w)]);
            let queue = [[viewTarget(w), 0]];
            for (let i = 0; i < queue.length; i++) {
                let [id, level] = queue[i];
                if (level >= depth)
                    continue;
                for (let n of adj.get(id) || [])
                    if (!ids.has(n)) {
                        ids.add(n);
                        queue.push([n, level + 1]);
                    }
            }
        }
        if (w.graphTags || w.graphSector) {
            let filtered = new Set([...ids].filter(id => { let o = co(id) || pe(id); return id === viewTarget(w) || (!w.graphTags || o?.tag === w.graphTags || o?.tags?.includes(w.graphTags)) && (!w.graphSector || o?.sector === w.graphSector || (o?.companies || []).some(c => co(c)?.sector === w.graphSector)); }));
            ids = filtered;
        }
        const allCount = ids.size, groupOwners = new Set(ps.flatMap(p => p.companies || []));
        const grouped = new Map(), hidden = new Set();
        if (w.graphCollapse === 'yes' && (mode === 'all' || mode === 'current')) {
            for (const person of ps) {
                const owner = person.companies?.[0];
                if (!owner || !ids.has(owner) || !ids.has(person.id) || person.id === viewTarget(w) || person.id === w.selected || w.graphExpanded === owner || w.graphQuery && match(names.get(person.id).label, w.graphQuery))
                    continue;
                hidden.add(person.id);
                grouped.set(owner, (grouped.get(owner) || 0) + 1);
            }
        } // A bounded page, not a truncated graph: keep the contextual anchor on
        // every page and retain the complete filtered relation set for inspection.
        const scope = viewTarget(w), anchor = ids.has(scope) && names.has(scope) ? scope : '', ordered = [...ids].filter(id => !hidden.has(id) && id !== anchor);
        ordered.sort((a, b) => { let hit = w.graphQuery ? Number(match(names.get(b).label, w.graphQuery)) - Number(match(names.get(a).label, w.graphQuery)) : 0; return hit || names.get(a).label.localeCompare(names.get(b).label, profileLocale()) || a.localeCompare(b); });
        const pageSize = 160 - (anchor ? 1 : 0), pages = Math.max(1, Math.ceil(ordered.length / pageSize));
        let page = Math.max(1, Math.min(pages, Math.floor(Number(w.graphPage) || 1)));
        if (w.graphJump) {
            let at = ordered.indexOf(w.graphJump);
            if (at >= 0)
                page = Math.floor(at / pageSize) + 1;
            delete w.graphJump;
        }
        w.graphPage = String(page);
        const display = [...(anchor ? [anchor] : []), ...ordered.slice((page - 1) * pageSize, page * pageSize)], eligible = ids, allEdges = edges.filter(e => eligible.has(e.a) && eligible.has(e.b));
        ids = new Set(display);
        const pageEdges = allEdges.filter(e => ids.has(e.a) && ids.has(e.b));
        edges = pageEdges.length > 1200 ? [...pageEdges].sort((a, b) => Number(b.a === w.selected || b.b === w.selected) - Number(a.a === w.selected || a.b === w.selected)).slice(0, 1200) : pageEdges;
        let nodes = new Map();
        let rings = [display.filter(id => names.get(id).k === 'company' && id !== viewTarget(w)), display.filter(id => names.get(id).k === 'person' && id !== viewTarget(w))];
        rings.forEach((arr, j) => arr.forEach((id, i) => { const a = -Math.PI / 2 + 2 * Math.PI * i / Math.max(1, arr.length) + (j ? 1.1 : 0); let x = 300 + (j ? 250 : 158) * Math.cos(a), y = 190 + (j ? 155 : 105) * Math.sin(a); if (w.graphLayout === 'structured') {
            let cols = Math.max(1, Math.ceil(Math.sqrt(arr.length * 1.6)));
            x = 40 + 520 * ((i % cols) + .5) / cols;
            y = (j ? 210 : 25) + 145 * (Math.floor(i / cols) + .5) / Math.ceil(arr.length / cols);
        }
        else if (w.graphLayout === 'organic') {
            let phase = i * 2.3999632297 + j;
            let radius = Math.sqrt((i + .5) / Math.max(arr.length, 1));
            x = 300 + 250 * radius * Math.cos(phase);
            y = 190 + 155 * radius * Math.sin(phase);
        } nodes.set(id, { ...names.get(id), x, y, r: j ? 14 : 20 }); }));
        if (viewTarget(w) && ids.has(viewTarget(w)))
            nodes.set(viewTarget(w), { ...names.get(viewTarget(w)), x: 300, y: 190, r: 30 });
        for (let [id, n] of nodes) {
            let pos = w.graphNodes?.[id];
            if (Array.isArray(pos) && pos.length === 2 && pos.every(Number.isFinite)) {
                n.x = pos[0];
                n.y = pos[1];
            }
        }
        let selected = nodes.get(w.selected);
        const choice = (field, value, label) => `<button class="lab-btn ${String(w[field] || (field === 'graphLayer' ? 'all' : field === 'graphLayout' ? 'radial' : '1')) === value ? 'selected-option' : ''}" data-a="graph-option:${w.id}:${field}:${value}">${esc(label)}</button>`;
        return moduleDefaultButton(w) + namedViewTools(w) + header('Constellation', `${allCount} nœuds · ${edges.length} liens affichés`, btn(tr('Recentrer'), 'greset:' + w.id, 'target')) + `<div class="row wrap">${choice('graphLayer', 'all', tr('Tous les liens'))}${choice('graphLayer', 'current', tr('Actuels'))}${choice('graphLayer', 'history', tr('Historiques'))}${choice('graphLayer', 'companies', tr('Interentreprises'))}${viewTarget(w) ? ['1', '2', '3', 'all'].map(d => choice('graphDepth', d, d === 'all' ? 'Sans limite de profondeur' : 'Profondeur ' + d)).join('') : ''}</div><div class="row wrap">${choice('graphLayout', 'radial', 'Radial')}${choice('graphLayout', 'organic', tr('Organique'))}${choice('graphLayout', 'structured', tr('Structuré'))}<label>${tr("Rechercher un nœud")} <input data-graph-field="${w.id}:graphQuery" value="${esc(w.graphQuery || '')}"></label><label>${tr("Étiquette")} <select data-graph-field="${w.id}:graphTags"><option value="">${tr("Toutes")}</option>${[...new Set([...cs, ...ps].flatMap(o => [o.tag, ...(o.tags || [])]).filter(Boolean))].map(t => `<option value="${esc(t)}" ${w.graphTags === t ? 'selected' : ''}>${esc(t)}</option>`).join('')}</select></label><label>${tr("Secteur")} <select data-graph-field="${w.id}:graphSector"><option value="">${tr("Tous")}</option>${[...new Set(cs.map(o => o.sector).filter(Boolean))].map(t => `<option value="${esc(t)}" ${w.graphSector === t ? 'selected' : ''}>${esc(t)}</option>`).join('')}</select></label><label><input type="checkbox" data-graph-field="${w.id}:graphArchived" ${w.graphArchived === 'yes' ? 'checked' : ''}> Archives</label>${btn(tr('Réinitialiser les positions'), 'graph-layout-reset:' + w.id, 'reset')}</div><div class="row wrap"><label><input type="checkbox" data-graph-field="${w.id}:graphCollapse" ${w.graphCollapse === 'yes' ? 'checked' : ''}> ${tr("Replier les contacts par entreprise")}</label>${w.graphCollapse === 'yes' ? `<label>${tr("Groupe déployé")} <select data-graph-field="${w.id}:graphExpanded"><option value="">${tr("Tous repliés")}</option>${cs.filter(c => groupOwners.has(c.id)).map(c => `<option value="${esc(c.id)}" ${w.graphExpanded === c.id ? 'selected' : ''}>${esc(c.name)}</option>`).join('')}</select></label><small>${hidden.size} contact(s) replié(s) · les liens ne sont pas modifiés.</small>` : ''}</div><div class="row wrap">${btn('SVG', 'graph-export:' + w.id + ':svg', 'graph')}${btn('PNG', 'graph-export:' + w.id + ':png', 'graph')}${btn('PDF', 'graph-export:' + w.id + ':pdf', 'note')}${btn('Zoom −', 'gzoom:' + w.id + ':-1', 'minus')}${btn('Zoom +', 'gzoom:' + w.id + ':1', 'plus')}${viewTarget(w) ? btn(tr('Réseau global'), 'open:relations:', 'graph') : ''}</div>${pages > 1 ? `<div class="row wrap graph-pager" data-graph-page="${page}" data-graph-pages="${pages}">${page > 1 ? btn(tr('Précédent'), 'graph-page:' + w.id + ':' + (page - 1), 'arrow') : ''}<label>${tr('Page')} <input type="number" min="1" max="${pages}" step="1" value="${page}" data-graph-field="${w.id}:graphPage"></label><small>${page} / ${pages} · ${ordered.length + (anchor ? 1 : 0)} ${tr('Nœuds non repliés')}</small>${page < pages ? btn(tr('Suivant'), 'graph-page:' + w.id + ':' + (page + 1), 'arrow') : ''}</div>` : ''}<p class="hint">${edges.length} / ${allEdges.length} ${tr('Liens affichés')} · ${tr('Les liens hors page restent consultables depuis chaque nœud.')}</p><div class="graphbox" data-graph="${w.id}" data-total="${allCount}" data-shown="${display.length}" data-hidden="${hidden.size}" data-page="${page}" data-pages="${pages}" data-edges="${edges.length}" data-all-edges="${allEdges.length}"><svg viewBox="0 0 600 380" role="img" aria-label="Relations explicites et historiques"><g data-graph-transform="${w.id}" transform="translate(${w.panX || 0} ${w.panY || 0}) translate(300 190) scale(${w.zoom || 1}) translate(-300 -190)">${edges.map(e => { const a = nodes.get(e.a), b = nodes.get(e.b); return `<g class="relation-edge" data-edge-type="${e.t}"><title>${esc(e.label)}</title><line x1="${a.x}" y1="${a.y}" x2="${b.x}" y2="${b.y}" stroke="${e.t === 'companies' ? '#d9aa68' : 'var(--muted)'}" stroke-width="${e.t === 'companies' ? 2 : 1.4}" ${e.t === 'history' ? 'stroke-dasharray="5 4"' : ''}/>${e.t === 'companies' ? `<text x="${(a.x + b.x) / 2}" y="${(a.y + b.y) / 2 - 4}" text-anchor="middle" font-size="9" fill="var(--ink)">${esc(e.label.slice(0, 30))}</text>` : ''}</g>`; }).join('')}${[...nodes.values()].map(n => `<g role="button" tabindex="0" aria-label="${esc(n.label)}" data-a="gselect:${w.id}:${n.id}" data-node="${n.id}" transform="translate(${n.x} ${n.y})"><circle r="${n.r}" fill="${n.k === 'company' ? 'var(--accent)' : '#b4a1cf'}" stroke="${w.graphQuery && match(n.label, w.graphQuery) ? '#e5b34e' : w.selected === n.id ? 'var(--ink)' : 'var(--paper)'}" stroke-width="${w.graphQuery && match(n.label, w.graphQuery) ? 4 : 2}"/><text text-anchor="middle" y="4" font-size="11" fill="${n.k === 'company' ? 'var(--accent-ink)' : '#29203b'}">${esc(n.label.slice(0, 2).toUpperCase())}</text>${grouped.has(n.id) ? `<text x="${n.r - 1}" y="${-n.r + 1}" text-anchor="middle" font-size="10" fill="var(--ink)" font-weight="bold">+${grouped.get(n.id)}</text>` : ''}${nodes.size <= 24 || w.selected === n.id || w.graphQuery && match(n.label, w.graphQuery) ? `<text text-anchor="middle" y="${n.r + 12}" font-size="9" fill="var(--ink)">${esc(n.label.slice(0, 26))}</text>` : ''}</g>`).join('')}</g></svg></div><div class="graphlegend"><span>${tr("Trait continu : rattachement actuel")}</span><span>${tr("Pointillé : échange historique")}</span><span>${tr("Ocre : relation déclarée")}</span></div>${selected ? `<div class="graphselected"><h3>${esc(selected.label)}</h3>${btn(tr('Fiche'), 'open:' + selected.k + ':' + selected.id, 'arrow')}${btn('Chronos', 'open:timeline:' + selected.id, 'time')}${btn(tr('Réseau contextuel'), 'open:relations:' + selected.id, 'graph')}${selected.k === 'company' && w.graphCollapse === 'yes' ? btn(w.graphExpanded === selected.id ? tr('Replier ce groupe') : tr('Déployer ce groupe'), 'graph-option:' + w.id + ':graphExpanded:' + (w.graphExpanded === selected.id ? '' : selected.id), 'people') : ''}${graphLinkList(w, selected, allEdges, names, ids)}</div>` : '<p class="hint">Sélectionner un nœud pour consulter les liens et leur origine.</p>'}`;
    }
    // Date filtering is shared across vertical, proportional and comparative views.
    function graphLinkList(w, selected, edges, names, visible) { let a = edges.filter(e => e.a === selected.id || e.b === selected.id), pages = Math.max(1, Math.ceil(a.length / 40)), p = Math.max(1, Math.min(pages, Number(w.graphLinkPage) || 1)); w.graphLinkPage = String(p); return `<div class="graph-link-list"><h4>${tr('Relations du nœud')} · ${a.length}</h4>${a.slice((p - 1) * 40, p * 40).map(e => { let id = e.a === selected.id ? e.b : e.a; return `<div class="row wrap"><span class="grow">${esc(names.get(e.a).label)} → ${esc(names.get(e.b).label)} : ${esc(e.label)}${visible.has(id) ? '' : ' · ' + tr('Hors page')}</span>${btn(tr('Centrer'), 'graph-jump:' + w.id + ':' + id, 'target')}</div>`; }).join('') || empty(tr('Aucune relation déclarée'))}${pages > 1 ? `<div class="row">${p > 1 ? btn(tr('Précédent'), 'graph-link-page:' + w.id + ':' + (p - 1), 'arrow') : ''}<small>${p}/${pages}</small>${p < pages ? btn(tr('Suivant'), 'graph-link-page:' + w.id + ':' + (p + 1), 'arrow') : ''}</div>` : ''}</div>`; }
    const chronoFamilies = [['chronoCompanies', 'companies', 'Entreprises'], ['chronoContacts', 'contacts', 'Contacts'], ['chronoOffers', 'offers', 'Annonces'], ['chronoApps', 'apps', 'Candidatures']];
    const chronoGroups = new Map(), chronoSelected = new Map();
    function chronoIDs(w, k) { return new Set(String(w[k] || '').split(',').filter(x => /^[0-9a-f-]{36}$/.test(x))); }
    function chronoSelectionDialog(w) { let d = labDialog(tr('Sélection personnalisée'), `<form><p class="hint">${tr('Plusieurs valeurs : au moins une par catégorie ; les catégories se combinent.')}</p>${chronoFamilies.map(([f, k, l]) => { let ids = chronoIDs(w, f); return `<label>${tr(l)}<select name="${f}" multiple size="5">${db[k].filter(o => o.state !== 'trash' || ids.has(o.id)).sort((a, b) => labelRecord(k, a.id).localeCompare(labelRecord(k, b.id), profileLocale())).map(o => `<option value="${esc(o.id)}" ${ids.has(o.id) ? 'selected' : ''}>${esc(labelRecord(k, o.id))}</option>`).join('')}</select></label>`; }).join('')}<button class="lab-btn primary" type="submit">${tr('Appliquer les filtres')}</button><button type="button" class="lab-btn" data-chrono-clear-selection>${tr('Effacer les filtres')}</button></form>`); d.querySelector('[data-chrono-clear-selection]').onclick = () => d.querySelectorAll('option').forEach(x => x.selected = false); labForm(d, async (fd) => { for (let [f] of chronoFamilies) {
        let a = fd.getAll(f);
        if (a.length > 40)
            throw Error(tr('40 éléments maximum par catégorie.'));
    } for (let [f] of chronoFamilies)
        w[f] = fd.getAll(f).join(','); rememberScroll(); d.close(); render(); }); }
    function chronoFilter(w, events) { let sel = Object.fromEntries(chronoFamilies.map(([f]) => [f, chronoIDs(w, f)])); return events.filter(e => e.state !== 'trash' && (w.chronoArchived === 'yes' || e.state !== 'archived') && (!w.chronoTag || e.tag === w.chronoTag || e.tags?.includes(w.chronoTag)) && (!w.type || e.type === w.type) && (!w.scope || e.company === w.scope) && match(e, w.filter) && (!w.chronoOrigin || w.chronoOrigin === 'all' || (w.chronoOrigin === 'automatic') === (e.automatic === 'true')) && (!sel.chronoCompanies.size || sel.chronoCompanies.has(e.company)) && (!sel.chronoContacts.size || (e.contacts || []).some(id => sel.chronoContacts.has(id))) && (!sel.chronoOffers.size || sel.chronoOffers.has(e.offer)) && (!sel.chronoApps.size || sel.chronoApps.has(e.app))); }
    function chronoPreviewHTML(e) { return e ? `<div class="row"><b class="grow">${esc(e.title)}</b>${btn(tr('Ouvrir la fiche'), 'open:event:' + e.id, 'arrow')}<button type="button" class="iconbtn" data-chrono-close aria-label="${tr('Fermer')}">${ico('close')}</button></div><small>${esc(date(e.date))} ${esc(e.time || '')} · ${esc(e.type)} · ${esc(companyName(e.company))}</small><div class="rich-note">${richNote(e.notes || '')}</div><p class="hint">${esc((e.contacts || []).map(id => person(pe(id))).join(' · '))}</p>` : ''; }
    function chronoPreview(w, id) { let e = get('events', id); if (!w || !e)
        return; chronoSelected.set(w.id, id); let panel = document.querySelector('[data-chrono-preview="' + w.id + '"]'); if (panel) {
        panel.innerHTML = chronoPreviewHTML(e);
        panel.hidden = false;
    } document.querySelectorAll('[data-chrono-event][data-chrono-owner="' + w.id + '"]').forEach(x => x.setAttribute('aria-pressed', String(x.dataset.chronoEvent === id))); }
    function chronoRange(w, from, to) { let low = Date.parse('0001-01-01'), high = Date.parse('9999-12-31'); if (!Number.isFinite(from) || !Number.isFinite(to))
        return; let a = Math.max(low, Math.min(high, Math.round(from / dayms) * dayms)), b = Math.max(a, Math.min(high, Math.round(to / dayms) * dayms)); w.chronoFrom = dayISO(a); w.chronoTo = dayISO(b); w.chronoAnchor = w.chronoFrom; w.chronoScale = 'custom'; }
    function openChronoGroup(wid, key) { let w = getActual(wid), rows = chronoGroups.get(wid)?.get(key); if (!w || !rows?.length)
        return; let page = 0, limit = 40, dialog = labDialog(tr('Événements regroupés'), `<div class="row wrap"><b>${rows.length} ${tr('événements')}</b><button type="button" class="lab-btn" data-group-zoom>${tr('Cadrer le groupe')}</button></div><div data-group-items></div><div class="row"><button type="button" class="lab-btn" data-group-prev>${tr('Précédent')}</button><small data-group-page></small><button type="button" class="lab-btn" data-group-next>${tr('Suivant')}</button></div>`); let total = Math.ceil(rows.length / limit); function draw() { dialog.querySelector('[data-group-items]').innerHTML = rows.slice(page * limit, (page + 1) * limit).map(e => `<div class="lab-session"><div><b>${esc(e.title)}</b><small>${esc(date(e.date))} ${esc(e.time || '')} · ${esc(e.type)}</small></div><button type="button" class="lab-btn" data-group-event="${esc(e.id)}">${tr('Ouvrir')}</button></div>`).join(''); dialog.querySelector('[data-group-page]').textContent = (page + 1) + '/' + total; dialog.querySelector('[data-group-prev]').disabled = page === 0; dialog.querySelector('[data-group-next]').disabled = page + 1 >= total; dialog.querySelectorAll('[data-group-event]').forEach(x => x.onclick = () => { dialog.close(); openWin('event', x.dataset.groupEvent); }); } dialog.querySelector('[data-group-prev]').onclick = () => { if (page > 0)
        page--; draw(); }; dialog.querySelector('[data-group-next]').onclick = () => { if (page + 1 < total)
        page++; draw(); }; dialog.querySelector('[data-group-zoom]').onclick = () => { let dates = rows.map(e => Date.parse(e.date)); chronoRange(w, dates.reduce((a, b) => Math.min(a, b), Infinity), dates.reduce((a, b) => Math.max(a, b), -Infinity)); rememberScroll(); dialog.close(); render(); }; draw(); }
    function businessChronos(w, events, global) {
        const filtered = chronoFilter(w, events), all = filtered.filter(e => (!w.chronoFrom || e.date >= w.chronoFrom) && (!w.chronoTo || e.date <= w.chronoTo));
        let criteria = { fiche: viewTarget(w) || 'globale', type: w.type || 'tous', entreprise: w.scope || 'toutes', recherche: w.filter || '', du: w.chronoFrom || '', au: w.chronoTo || '', origine: w.chronoOrigin || 'all', etiquette: w.chronoTag || '', archives: w.chronoArchived === 'yes' };
        for (let [f] of chronoFamilies)
            criteria[f] = [...chronoIDs(w, f)];
        chronoExportSelections.set(w.id, { events: all.map(e => ({ id: e.id, rev: e.rev })), context: JSON.stringify(criteria) });
        const mode = w.chrono || 'vertical', opt = (v, t) => `<button class="lab-btn ${mode === v ? 'selected-option' : ''}" data-a="chrono-option:${w.id}:chrono:${v}">${esc(tr(t))}</button>`;
        const tools = moduleDefaultButton(w) + (w.kind === 'timeline' ? namedViewTools(w) : '') + `<div class="row wrap chrono-tools"><label>${tr("Recherche")} <input data-chrono-field="${w.id}:filter" value="${esc(w.filter || '')}"></label><label>${tr("Échelle")} <select data-chrono-field="${w.id}:chronoScale">${[['all', 'Tout'], ['day', 'Jour'], ['week', 'Semaine'], ['month', 'Mois'], ['quarter', 'Trimestre'], ['year', 'Année'], ['custom', 'Personnalisée']].map(([v, l]) => `<option value="${v}" ${(w.chronoScale || 'all') === v ? 'selected' : ''}>${esc(tr(l))}</option>`).join('')}</select></label><label>${tr("Date repère")} <input type="date" data-chrono-field="${w.id}:chronoAnchor" value="${esc(w.chronoAnchor || profileDay())}"></label>${btn(tr('Précédent'), 'chrono-nav:' + w.id + ':prev', 'arrow')}${btn(tr('Aujourd’hui'), 'chrono-nav:' + w.id + ':today', 'calendar')}${btn(tr('Suivant'), 'chrono-nav:' + w.id + ':next', 'arrow')}<label>${tr("Étiquette")} <select data-chrono-field="${w.id}:chronoTag"><option value="">${tr("Toutes")}</option>${[...new Set(events.flatMap(e => [e.tag, ...(e.tags || [])]).filter(Boolean))].map(t => `<option value="${esc(t)}" ${w.chronoTag === t ? 'selected' : ''}>${esc(t)}</option>`).join('')}</select></label><label>Archives <select data-chrono-field="${w.id}:chronoArchived"><option value="no">${tr("Exclues")}</option><option value="yes" ${w.chronoArchived === 'yes' ? 'selected' : ''}>${tr("Incluses")}</option></select></label><label>${tr("Du")} <input type="date" data-chrono-field="${w.id}:chronoFrom" value="${esc(w.chronoFrom || '')}"></label><label>${tr("Au")} <input type="date" data-chrono-field="${w.id}:chronoTo" value="${esc(w.chronoTo || '')}"></label><select aria-label="Origine" data-chrono-field="${w.id}:chronoOrigin"><option value="all">${tr("Toutes origines")}</option><option value="manual" ${w.chronoOrigin === 'manual' ? 'selected' : ''}>${tr("Interactions saisies")}</option><option value="automatic" ${w.chronoOrigin === 'automatic' ? 'selected' : ''}>${tr("Événements automatiques")}</option></select><select aria-label="Type" data-chrono-field="${w.id}:type"><option value="">${tr("Tous types")}</option>${[...new Set([...types, ...events.map(e => e.type)])].map(t => `<option value="${esc(t)}" ${w.type === t ? 'selected' : ''}>${esc(t)}</option>`).join('')}</select>${global && !viewTarget(w) ? `<select aria-label="${tr("Entreprise")}" data-chrono-field="${w.id}:scope"><option value="">${tr("Toutes entreprises")}</option>${db.companies.filter(c => c.state !== 'trash' && !activeMerge(c.id)).map(c => `<option value="${esc(c.id)}" ${w.scope === c.id ? 'selected' : ''}>${esc(c.name)}</option>`).join('')}</select>` : ''}</div><div class="row wrap">${btn(tr('Sélection personnalisée'), 'chrono-selection:' + w.id, 'people')}${opt('vertical', 'Liste')}${opt('horizontal', 'Frise proportionnelle')}${opt('lanes', 'Comparatif')}${btn(tr('Réinitialiser les filtres'), 'chrono-clear:' + w.id, 'reset')}${btn('PDF', 'chrono-export:' + w.id + ':pdf', 'note')}${btn('Excel', 'chrono-export:' + w.id + ':xlsx', 'folder')}<span class="hint">${all.length} ${tr("événements")}</span></div>` + (w.kind === 'timeline' ? chronoMiniPanel(w, filtered) + chronoIdlePanel(w, filtered) : '');
        let selected = all.find(e => e.id === chronoSelected.get(w.id));
        let preview = `<section class="chrono-preview" aria-live="polite" data-chrono-preview="${w.id}" ${selected ? '' : 'hidden'}>${chronoPreviewHTML(selected)}</section>`;
        let count = chronoFamilies.reduce((n, [f]) => n + chronoIDs(w, f).size, 0), summary = count ? `<p class="hint">${tr('Sélection personnalisée')} · ${count} ${tr('éléments')}</p>` : '';
        if (!all.length) {
            chronoGroups.delete(w.id);
            return tools + summary + empty(tr('Aucun événement correspondant'));
        }
        if (mode === 'vertical') {
            chronoGroups.delete(w.id);
            return tools + summary + preview + `<div class="timeline">${all.map(e => `<div class="time-row" style="--event:${color(e.type)}"><div class="time-date">${short(e.date)}<small>${esc(e.time || '')}</small></div><div class="time-rail"><span class="time-dot"></span></div><button type="button" class="time-card" data-chrono-owner="${w.id}" data-chrono-event="${esc(e.id)}" aria-pressed="${selected?.id === e.id}"><span class="event-kind">${esc(e.type)}${e.automatic === 'true' ? ' · ' + tr('Automatique') : ''}</span><b>${esc(e.title)}</b><span class="chrono-note-snippet">${esc((e.notes || '').slice(0, 240))}</span><small>${esc([global ? companyName(e.company) : '', ...(e.contacts || []).map(id => person(pe(id)))].filter(Boolean).join(' · '))}</small></button></div>`).join('')}</div>`;
        }
        const day = e => Date.parse(e.date + 'T00:00:00Z'), time = e => { let t = day(e), m = /^(\d\d):(\d\d)$/.exec(e.time || ''); return t + (m ? Number(m[1]) * 3600000 + Number(m[2]) * 60000 : dayms / 2); }, dates = all.map(day).filter(Number.isFinite);
        if (!dates.length)
            return tools + summary + empty(tr('Dates indisponibles'));
        const min = w.chronoFrom ? Date.parse(w.chronoFrom + 'T00:00:00Z') : dates.reduce((a, b) => Math.min(a, b), Infinity), last = w.chronoTo ? Date.parse(w.chronoTo + 'T00:00:00Z') : dates.reduce((a, b) => Math.max(a, b), -Infinity), span = Math.max(dayms, last - min + dayms), px = t => 4 + (t - min) / span * 92;
        let lookup = new Map(), seq = 0;
        chronoGroups.set(w.id, lookup);
        // The minimum rail width is 560px. 16 bins reserve enough room for a 29px
        // point; zoom changes the date interval, therefore density automatically.
        const lane = (title, rows) => { let buckets = new Map(); for (const e of rows) {
            let t = time(e);
            if (!Number.isFinite(t))
                continue;
            let bin = Math.min(15, Math.max(0, Math.floor((t - min) / span * 16)));
            if (!buckets.has(bin))
                buckets.set(bin, []);
            buckets.get(bin).push(e);
        } return `<div class="chronolane"><h4>${esc(title)}</h4><div class="chronorail">${[...buckets.values()].map(a => { let e = a[0], x = a.reduce((n, v) => n + time(v), 0) / a.length, key = String(seq++); lookup.set(key, a); return `<button class="chronopoint" type="button" style="left:${px(x)}%;--event:${color(e.type)}" ${a.length === 1 ? `data-chrono-owner="${w.id}" data-chrono-event="${esc(e.id)}" aria-pressed="${selected?.id === e.id}"` : `data-a="chrono-cluster:${w.id}:${key}"`} data-chrono-count="${a.length}" title="${esc(a.length === 1 ? e.title : a.length + ' ' + tr('événements'))}">${a.length === 1 ? '•' : a.length}</button>`; }).join('')}</div></div>`; };
        let groups = new Map();
        if (mode === 'lanes')
            for (const e of all) {
                const c = e.company || '';
                if (!groups.has(c))
                    groups.set(c, []);
                groups.get(c).push(e);
            }
        else
            groups.set('Chronos', all);
        return tools + summary + preview + `<p class="hint">${tr('Molette : zoom sur la date ; glisser le fond : déplacer la période. Clic : aperçu ; double-clic : fiche.')}</p><div class="chronoscroll" data-chrono-window="${w.id}" data-chrono-min="${min}" data-chrono-max="${min + span}"><div class="chronoscale">${[0, .25, .5, .75, 1].map(f => `<span style="left:${4 + 92 * f}%">${esc(dayISO(min + Math.min(span - 1, span * f)))}</span>`).join('')}</div>${[...groups].map(([k, a]) => lane(mode === 'lanes' ? (companyName(k) || tr('Sans entreprise')) : k, a)).join('')}</div>`;
    }
    document.addEventListener('change', e => { let v = e.target.dataset.chronoField; if (!v)
        return; let [id, f] = v.split(':'), w = getActual(id); if (w) {
        rememberScroll();
        w[f] = e.target.value;
        if (f === 'chronoScale' || f === 'chronoAnchor')
            chronoNavigate(w, 'anchor');
        else if (f === 'chronoFrom' || f === 'chronoTo') {
            w.chronoScale = 'custom';
            if (w.chronoFrom && w.chronoTo && w.chronoFrom > w.chronoTo) {
                if (f === 'chronoFrom')
                    w.chronoTo = w.chronoFrom;
                else
                    w.chronoFrom = w.chronoTo;
            }
        }
        render();
    } });
    // dev.4: explicit recruitment facts, agenda and descriptive analytics.
    const enumField = (n, l, choices, v = '') => selectField(n, l, '<option value="">Non renseigné</option>' + choices.map(([id, label]) => `<option value="${esc(id)}" ${v === id ? 'selected' : ''}>${esc(label)}</option>`).join('') + (v && !choices.some(c => c[0] === v) ? `<option value="${esc(v)}" selected>${esc(v)} (ancien)</option>` : ''));
    const moneyPeriods = [['hour', 'Heure'], ['month', 'Mois'], ['year', 'Année']], moneyNatures = [['gross', 'Brut'], ['net', 'Net']];
    const milestoneLabels = { reply: 'Réponse humaine reçue', interview: 'Entretien effectivement réalisé', proposal: 'Proposition effectivement reçue' };
    const repeatUnits = [['daily', 'Jour'], ['weekly', 'Semaine'], ['monthly', 'Mois'], ['quarterly', 'Trimestre'], ['yearly', 'Année']];
    function profileDay() { try {
        return new Date().toLocaleDateString('sv-SE', preferences.timezone ? { timeZone: preferences.timezone } : undefined);
    }
    catch (e) {
        return new Date().toLocaleDateString('sv-SE');
    } }
    function businessFields(k, o, m) {
        let b = '';
        if (['company', 'offer', 'event', 'doc'].includes(k))
            b += selectField('campaigns', 'Campagnes associées', options(db.campaigns.filter(x => x.state !== 'trash'), o.campaigns || (m.id ? [] : m.campaign ? [m.campaign] : []), '', x => x.id, x => x.title), false, true);
        if (k === 'event')
            b += enumField('milestone', 'Jalon de recrutement confirmé (candidature requise)', Object.entries(milestoneLabels), o.milestone) + selectField('task', 'Action source', options(db.tasks.filter(x => x.state !== 'trash'), o.task || '', 'Aucune', x => x.id, x => x.title));
        if (k === 'offer')
            b += enumField('salaryPeriod', 'Période', moneyPeriods, o.salaryPeriod) + enumField('salaryNature', 'Nature du salaire annoncé', moneyNatures, o.salaryNature) + `<p class="hint">${tr("Montants numériques uniquement pour les bornes comparables.")}</p>`;
        if (k === 'app') {
            const group = (prefix, title) => `<h3>${title}</h3><div class="row wrap">${input(prefix + 'Min', 'Minimum', o[prefix + 'Min'] || '')}${input(prefix + 'Max', 'Maximum', o[prefix + 'Max'] || '')}${input(prefix + 'Currency', tr('Devise'), o[prefix + 'Currency'] || '')}</div><div class="row wrap">${enumField(prefix + 'Period', 'Période', moneyPeriods, o[prefix + 'Period'])}${enumField(prefix + 'Nature', 'Nature', moneyNatures, o[prefix + 'Nature'])}</div>`;
            b += group('salary', 'Rémunération attendue (structurée)') + group('proposal', 'Proposition reçue (structurée)') + `<p class="hint">Les dates de réponse, entretien et proposition sont déclarées dans les échanges. Un changement de statut ne crée pas un échange réel.</p>`;
        }
        if (k === 'task')
            b += `<h3>${tr("Récurrence")}</h3>${enumField('recurrence', 'Unité (vide = aucune)', repeatUnits, o.recurrence)}${input('repeatEvery', 'Toutes les N unités (1 à 365)', o.repeatEvery || '1', false, 'number')}${enumField('repeatMode', 'Calcul de la prochaine échéance', [['fixed', 'À dates fixes'], ['after', 'Après achèvement']], o.repeatMode || 'fixed')}<p class="hint">La prochaine occurrence est créée à la validation de l’achèvement. Les précédentes restent historisées.</p>${input('completedDate', 'Date réelle de fin (facultative)', o.completedDate || '', false, 'date')}`;
        if (k === 'campaign')
            b += `<h3>${tr("Objectifs numériques facultatifs")}</h3>${input('objectiveSent', 'Candidatures envoyées', o.objectiveSent || '', false, 'number')}${input('objectiveInterviews', 'Candidatures avec entretien', o.objectiveInterviews || '', false, 'number')}${input('objectiveOffers', 'Candidatures avec proposition', o.objectiveOffers || '', false, 'number')}`;
        return b;
    }
    function businessDetail(w) {
        const o = get(collection[w.kind], w.target);
        if (!o)
            return '';
        if (w.kind === 'app')
            return `<h3>${tr("Jalons confirmés")}</h3><div class="row wrap">${Object.entries(milestoneLabels).map(([m, l]) => btn(l, 'milestone:' + o.id + ':' + m, 'plus')).join('')}</div>${db.events.filter(e => e.app === o.id && e.milestone && e.state !== 'trash' && e.automatic !== 'true').map(e => `<div class="row"><span class="grow">${esc(milestoneLabels[e.milestone] || e.milestone)} · ${esc(e.date)}</span>${btn(tr('Consulter'), 'open:event:' + e.id, 'arrow')}</div>`).join('')}<p class="hint">${tr("Ces jalons sont distincts des changements de statut automatiques.")}</p>`;
        if (w.kind === 'task') {
            let children = db.tasks.filter(x => x.previousTask === o.id && x.state !== 'trash');
            return `<p class="hint">${o.completedDate ? 'Terminée le ' + esc(o.completedDate) : ''}${o.recurrence ? ' · Récurrence ' + esc(o.repeatEvery) + ' × ' + esc(repeatUnits.find(x => x[0] === o.recurrence)?.[1] || o.recurrence) + ' · ' + (o.repeatMode === 'after' ? 'après achèvement' : 'dates fixes') : ''}</p>${o.previousTask ? btn(tr('Occurrence précédente'), 'open:task:' + o.previousTask, 'arrow') : ''}${children.map(x => btn('Occurrence suivante · ' + x.date, 'open:task:' + x.id, 'arrow')).join('')}<h3>${tr("Échanges et historique de l’action")}</h3>${db.events.filter(e => e.task === o.id && e.state !== 'trash').map(e => `<div class="row"><span class="grow">${esc(e.title)} · ${esc(e.date)}</span>${btn(tr('Ouvrir'), 'open:event:' + e.id, 'arrow')}</div>`).join('')}`;
        }
        if (w.kind === 'campaign') {
            return `<h3>${tr("Objectifs")}</h3><p>${esc(o.objectiveSent || '—')} envois · ${esc(o.objectiveInterviews || '—')} entretiens · ${esc(o.objectiveOffers || '—')} propositions</p>${btn(tr('Statistiques de la campagne'), 'campaign-stat:' + o.id, 'grid')}`;
        }
        if (w.kind === 'event' && o.automatic === 'true')
            return `<p class="hint">Événement de gestion automatique, non compté comme interaction réelle. Le contenu ne peut pas être modifié.</p>`;
        return '';
    }
    function milestoneDialog(id, m) { const a = get('apps', id); if (!a || !milestoneLabels[m])
        return; const d = labDialog(milestoneLabels[m], `<form><p>${esc(a.title)} · ${esc(companyName(a.company))}</p><p class="hint">Déclarer un fait réellement intervenu. Un accusé de réception automatique ne constitue pas une réponse humaine.</p>${input('title', tr('Titre'), milestoneLabels[m], true)}${input('date', 'Date réelle', profileDay(), true, 'date')}${textArea('notes', tr('Compte rendu'), '', false)}<button class="lab-btn" type="submit">${tr("Enregistrer le jalon")}</button></form>`); labForm(d, async (fd) => { await api('events', 'POST', { title: String(fd.get('title')), date: String(fd.get('date')), notes: String(fd.get('notes')), type: m === 'interview' ? 'Entretien' : 'Autre message', milestone: m, app: id, company: a.company, offer: a.offer || '' }); d.close(); await refreshData(); toast(tr('Jalon réel enregistré')); }); }
    function completeTaskDialog(t) { const related = Boolean(t.company || t.offer || t.app || t.contacts?.length); const d = labDialog(tr('Terminer l’action'), `<form><p>${esc(t.title)}</p>${input('completedDate', 'Date réelle d’achèvement', profileDay(), true, 'date')}${t.recurrence ? '<p class="hint">La prochaine occurrence sera créée si elle n’existe pas déjà.</p>' : ''}${related ? `<label class="row"><input type="checkbox" name="recordEvent"> ${tr("Consigner un échange réellement intervenu")}</label><div id="completed-event-fields" hidden>${input('title', tr('Titre'), t.title)}${selectField('type', tr('Nature'), options(types, 'Courriel', '', x => x, x => x))}${textArea('notes', tr('Compte rendu'))}</div>` : '<p class="hint">Action indépendante : aucun échange professionnel ne sera inventé.</p>'}<button type="submit" class="lab-btn">${tr("Confirmer l’achèvement")}</button></form>`); const check = d.querySelector('[name=recordEvent]'); if (check)
        check.onchange = () => { d.querySelector('#completed-event-fields').hidden = !check.checked; }; labForm(d, async (fd) => { const data = { rev: t.rev, status: 'Terminée', completedDate: String(fd.get('completedDate')) }; if (fd.has('recordEvent'))
        data.completionEvent = { title: String(fd.get('title')), type: String(fd.get('type')), notes: String(fd.get('notes')) }; await api('tasks/' + t.id, 'PATCH', data); d.close(); await refreshData(); toast(tr('Action terminée')); }); }
    const dparse = s => new Date((s || profileDay()) + 'T00:00:00Z'), dstr = d => d.toISOString().slice(0, 10), dadd = (d, n) => new Date(d.getTime() + n * 86400000);
    function agendaContent(w) {
        let mode = w.agendaMode || 'month', anchor = dparse(w.agendaDate || profileDay());
        if (!Number.isFinite(+anchor))
            anchor = dparse(profileDay());
        const a = get('campaigns', w.target) ? campaignRecords('tasks', w.target) : active(db.tasks), day = dstr(anchor), sort = (a, b) => (a.date || '9999').localeCompare(b.date || '9999') || (a.time || '').localeCompare(b.time || '') || a.title.localeCompare(b.title);
        const dated = a.filter(t => t.date).sort(sort), undated = a.filter(t => !t.date).sort(sort);
        let start = mode === 'month' ? new Date(Date.UTC(anchor.getUTCFullYear(), anchor.getUTCMonth(), 1)) : mode === 'week' ? dadd(anchor, -((anchor.getUTCDay() - (preferences.weekStart === '0' ? 0 : 1) + 7) % 7)) : anchor;
        const show = mode === 'month' ? dadd(start, -((start.getUTCDay() - (preferences.weekStart === '0' ? 0 : 1) + 7) % 7)) : start;
        const heading = mode === 'month' ? anchor.toLocaleDateString(profileLocale(), { month: 'long', year: 'numeric', timeZone: 'UTC' }) : mode === 'week' ? dstr(start) + ' — ' + dstr(dadd(start, 6)) : mode === 'day' ? day : 'Toutes les actions';
        const tools = moduleDefaultButton(w) + header('Agenda', a.filter(t => !t.done && t.status !== 'Annulée').length + ' ' + tr('actions en attente'), btn(tr('Ajouter'), 'agenda-add:' + day + ':' + (get('campaigns', w.target) ? w.target : ''), 'plus', 'primary')) + `<div class="row wrap calendar-nav">${[['month', 'Mois'], ['week', 'Semaine'], ['day', 'Jour'], ['list', 'Liste']].map(([m, l]) => btn(l, 'agenda-mode:' + w.id + ':' + m, '', mode === m ? 'primary' : '')).join('')}</div><div class="row wrap calendar-nav">${btn('‹', 'agenda-step:' + w.id + ':-1')}${btn(tr('Aujourd’hui'), 'agenda-today:' + w.id)}${btn('›', 'agenda-step:' + w.id + ':1')}<b>${esc(heading)}</b><input type="date" aria-label="Choisir une date" data-agenda-date="${w.id}" value="${day}"></div>`;
        const chip = t => `<button draggable="true" data-task-drag="${esc(t.id)}" data-a="open:task:${esc(t.id)}" class="calendar-task ${t.done ? 'task-completed' : ''}" title="${esc(t.status)} · ${esc(t.title)}"><small>${esc(t.time || '')}</small>${esc(t.title)}</button>`;
        let content = '';
        if (mode === 'list')
            content = taskRows(dated);
        else if (mode === 'day')
            content = `<div class="calendar-day full-day" data-agenda-day="${day}"><h3>${esc(day)}</h3>${dated.filter(t => t.date === day).map(chip).join('') || empty(tr('Aucune action'))}</div>`;
        else {
            let count = mode === 'month' ? 42 : 7;
            content = `<div class="calendar-scroll"><div class="calendar-grid">${Array.from({ length: 7 }, (_, i) => new Date(Date.UTC(2024, 0, preferences.weekStart === '0' ? 7 + i : 1 + i)).toLocaleDateString(profileLocale(), { weekday: 'short', timeZone: 'UTC' })).map(x => `<div class="calendar-weekday">${x}</div>`).join('')}${Array.from({ length: count }, (_, i) => { let d = dadd(show, i), v = dstr(d); return `<div class="calendar-day ${mode === 'month' && d.getUTCMonth() !== anchor.getUTCMonth() ? 'outside' : ''} ${v === profileDay() ? 'today' : ''}" data-agenda-day="${v}"><div class="row"><button class="calendar-number grow" data-a="agenda-open-day:${w.id}:${v}" aria-label="Ouvrir le ${v}">${d.getUTCDate()}</button><button class="calendar-add" aria-label="Ajouter le ${v}" data-a="agenda-add:${v}:${esc(get('campaigns', w.target) ? w.target : '')}">+</button></div>${dated.filter(t => t.date === v).map(chip).join('')}<button class="calendar-count" data-a="agenda-open-day:${w.id}:${v}" aria-label="${dated.filter(t => t.date === v).length} actions le ${v}">${dated.filter(t => t.date === v).length || ''}</button></div>`; }).join('')}</div></div><p class="hint">${tr("Glisse une action sur une autre date pour la reprogrammer.")}</p>`;
        }
        return tools + content + `<h3 style="margin-top:16px">Sans échéance (${undated.length})</h3>${taskRows(undated)}`;
    }
    let statCache = new Map(), statPending = new Map(), statEpoch = 0, statDrills = new Map();
    function invalidateStatistics() { statEpoch++; statCache.clear(); statPending.clear(); }
    const metricLabels = { reply: 'Réponse humaine', interview: 'Entretien réalisé', proposal: 'Proposition reçue', acceptance: 'Acceptation des propositions', refused: 'Refus par l’entreprise', noReply: 'Clôture sans réponse' };
    const delayLabels = { reply: 'Première réponse humaine', interview: 'Premier entretien réalisé', proposal: 'Première proposition datée', closure: 'Durée jusqu’à clôture', openAge: 'Ancienneté des candidatures ouvertes' };
    function statistics(w) {
        let key = new URLSearchParams();
        for (const f of ['From', 'To', 'Company', 'Campaign', 'Sector', 'Tag', 'Location', 'Status', 'Archived'])
            if (w['stat' + f])
                key.set(f.toLowerCase(), w['stat' + f]);
        const query = key.toString(), tab = w.statTab || 'summary';
        if (!statCache.has(query) && !statPending.has(query)) {
            const gen = statEpoch;
            statPending.set(query, gen);
            api('statistics?' + query).then(x => { if (statEpoch === gen) {
                statCache.set(query, x);
                statPending.delete(query);
                render();
            } }).catch(e => { if (statEpoch === gen) {
                statCache.set(query, { error: e.message });
                statPending.delete(query);
                render();
            } });
        }
        const s = statCache.get(query), tabs = [['summary', 'Synthèse'], ['companies', 'Entreprises'], ['contacts', 'Contacts'], ['events', 'Interactions'], ['recruitment', 'Recrutement'], ['campaigns', 'Campagnes']];
        let filters = `<details class="stat-filters" ${w.statCompany || w.statFrom || w.statTo ? 'open' : ''}><summary>${tr("Filtres cumulables")}</summary><form data-stats-form="${w.id}"><div class="row wrap">${input('From', 'Du', w.statFrom || '', false, 'date')}${input('To', 'Au', w.statTo || '', false, 'date')}</div>${selectField('Company', tr('Entreprise'), options(db.companies, w.statCompany || '', 'Toutes', x => x.id, x => x.name))}${selectField('Campaign', tr('Campagne'), options(db.campaigns, w.statCampaign || '', 'Toutes', x => x.id, x => x.title))}<div class="row wrap">${input('Sector', tr('Secteur'), w.statSector || '')}${input('Location', tr('Localisation exacte'), w.statLocation || '')}${input('Tag', tr('Étiquette'), w.statTag || '')}</div>${selectField('Status', tr('Statut candidature'), options(statuses, w.statStatus || '', 'Tous', x => x, x => x))}<label><input type="checkbox" name="Archived" ${w.statArchived === 'true' ? 'checked' : ''}> ${tr("Inclure les archives")}</label><button type="submit" class="btn primary">${tr("Appliquer les filtres")}</button>${btn(tr('Effacer'), 'stat-reset:' + w.id, 'reset')}</form></details>`;
        let b = moduleDefaultButton(w) + header(tr('Statistiques'), tr('Indicateurs descriptifs · aucune prédiction'), btn(tr('Actualiser'), 'stat-refresh', 'reset')) + `<div class="row wrap stat-tabs">${tabs.map(([k, l]) => btn(l, 'stat-tab:' + w.id + ':' + k, '', tab === k ? 'primary' : '')).join('')}</div>` + filters;
        if (!s)
            return b + empty(tr('Calcul des indicateurs…'));
        if (s.error || !s.counts)
            return b + empty('Calcul impossible : ' + (s.error || 'données indisponibles'));
        let drills = [];
        statDrills.set(w.id, drills);
        const drill = (ids, l = 'Consulter') => { if (!Array.isArray(ids) && !ids?.trend || Array.isArray(ids) && !ids.length)
            return ''; let i = drills.push(ids) - 1; return btn(l, 'stat-drill:' + w.id + ':' + i, 'arrow'); }, num = v => v == null ? tr('Non calculable') : Number(v).toLocaleString(profileLocale(), { maximumFractionDigits: 2 }), metricCard = (k, o) => `<div class="app-card stat-card"><small>${esc(tr(metricLabels[k]))}</small><strong>${o.rate == null ? 'Non calculable' : num(o.rate) + ' %'}</strong><p>${o.count} / ${o.denominator}</p>${drill(o.ids, 'Résultats')}${drill(o.denominatorIds, 'Population')}</div>`, group = (title, rows) => { if (!Array.isArray(rows) || !rows.length)
            return `<h3>${esc(tr(title))}</h3><p class="hint">${tr("Aucune donnée")}</p>`; const max = Math.max(1, ...rows.map(x => x.count)); return `<h3>${esc(tr(title))}</h3><div class="stat-groups">${rows.map(o => `<div class="stat-group"><div class="row"><span class="grow">${esc(o.label)}</span><b>${o.count}</b>${drill(o.ids)}</div><div class="stat-track"><div style="width:${100 * o.count / max}%"></div></div></div>`).join('')}</div>`; };
        if (tab === 'summary')
            b += dashboardGrid(s, drill) + trendPanel(w, s, drill);
        if (tab === 'companies')
            for (const [k, l] of [['sector', 'Secteurs'], ['country', 'Pays'], ['city', 'Villes'], ['legalForm', 'Formes juridiques'], ['employees', 'Effectifs'], ['companyTags', 'Étiquettes (plusieurs par fiche)'], ['companyContacts', 'Rattachements'], ['companyInteractions', 'Échanges sur la période'], ['companyRelations', 'Relations déclarées actuelles'], ['companyFirstInteraction', 'Premier échange sur la période'], ['companyLastInteraction', 'Dernier échange sur la période']])
                b += group(l, s.network[k]);
        if (tab === 'contacts')
            for (const [k, l] of [['contactCompanies', 'Entreprise actuelle'], ['contactInteractions', 'Nombre d’échanges sur la période']])
                b += group(l, s.network[k]);
        if (tab === 'events') {
            const u = w.statUnit || 'month';
            b += `<div class="app-grid">${[['manual', 'Événements manuels'], ['automatic', 'Événements de gestion'], ['exchanges', 'Échanges identifiés']].map(([k, l]) => `<div class="app-card"><small>${esc(tr(l))}</small><strong>${s.interactions[k].count}</strong>${drill(s.interactions[k].ids)}</div>`).join('')}</div><div class="row wrap">${[['day', 'Jour'], ['week', 'Semaine'], ['month', 'Mois'], ['quarter', 'Trimestre'], ['year', 'Année']].map(([k, l]) => btn(l, 'stat-unit:' + w.id + ':' + k, '', u === k ? 'primary' : '')).join('')}</div>` + group('Événements manuels dans le temps', s.interactions[u]) + group('Natures des événements manuels', s.interactions.types) + group('Gestion automatique', s.interactions.automaticTypes);
        }
        if (tab === 'recruitment') {
            let r = s.recruitment;
            b += `<div class="app-grid">${[['sent', 'Envoyées datées'], ['unknownSent', 'Envoi non daté / incertain'], ['drafts', 'Brouillons jamais envoyés']].map(([k, l]) => `<div class="app-card"><small>${esc(tr(l))}</small><strong>${r[k]}</strong>${drill(r[k + 'Ids'])}</div>`).join('')}${Object.keys(metricLabels).map(k => metricCard(k, r[k])).join('')}</div><p class="hint">Candidatures distinctes ; cohortes selon la date d’envoi déclarée. Les jalons réels peuvent être postérieurs à la période de sélection. Les dates absentes ne sont pas inventées.</p>${r.ignoredMilestoneIds.length ? `<p>${r.ignoredMilestoneIds.length} jalon(s) sans envoi confirmé, futurs ou antérieurs à l’envoi. ${drill(r.ignoredMilestoneIds)}</p>` : ''}${r.acceptancesWithoutProposal.length ? `<p>${r.acceptancesWithoutProposal.length} acceptation(s) sans proposition documentée, exclues du taux d’acceptation. ${drill(r.acceptancesWithoutProposal)}</p>` : ''}<h3>${tr("Délais en jours")}</h3><div class="stat-table-scroll"><table class="data-table"><thead><tr><th>${tr("Mesure")}</th><th>${tr("Médiane")}</th><th>${tr("Moyenne")}</th><th>Min–Max</th><th>n</th><th></th></tr></thead><tbody>${Object.entries(delayLabels).map(([k, l]) => { let o = r.delays[k]; return `<tr><td>${l}</td><td>${num(o.median)}</td><td>${num(o.mean)}</td><td>${o.count ? num(o.min) + ' – ' + num(o.max) : '—'}</td><td>${o.count}</td><td>${drill(o.ids)}</td></tr>`; }).join('')}</tbody></table></div>`;
            const dim = w.statCompare || 'channel';
            b += `<h3>${tr("Comparaisons")}</h3><select data-change="statCompare:${w.id}">${[['channel', 'Canal'], ['sector', 'Secteur'], ['location', 'Lieu'], ['contract', 'Contrat'], ['type', 'Type de candidature']].map(([k, l]) => `<option value="${k}" ${dim === k ? 'selected' : ''}>${esc(tr(l))}</option>`).join('')}</select>` + comparisonTable(s.comparisons[dim], num, drill) + `<h3>${tr("Rémunérations comparables")}</h3><p class="hint">Séparées par devise, périodicité et brut/net ; aucune conversion. Les montants libres ou incomplets sont exclus.</p><div class="stat-table-scroll"><table class="data-table"><thead><tr><th>${tr("Source / unité")}</th><th>${tr("Médiane borne basse")}</th><th>${tr("Médiane borne haute")}</th><th>n</th><th></th></tr></thead><tbody>${s.remuneration.map(g => `<tr><td>${esc(({ offers: 'Annonces', expectations: 'Attentes', proposals: 'Propositions' })[g.kind])}<small>${esc(g.label)}</small></td><td>${num(g.lower.median)} (n=${g.lower.count})</td><td>${num(g.upper.median)} (n=${g.upper.count})</td><td>${g.count}</td><td>${drill(g.ids)}</td></tr>`).join('')}</tbody></table></div><p class="hint">Non comparables / non renseignées : ${s.missingRemuneration.offers} annonces, ${s.missingRemuneration.expectations} attentes, ${s.missingRemuneration.proposals} propositions.</p>`;
        }
        if (tab === 'campaigns')
            b += comparisonTable(s.comparisons.campaign, num, drill) + s.comparisons.campaign.filter(g => g.key).map(g => `<div class="app-card"><h3>${esc(g.label)}</h3><p>${esc(g.status || '')} · ${esc(g.start || '—')} → ${esc(g.end || '—')}</p><p>Envois : ${g.sent} / ${esc(g.objectives?.sent || '—')} · Entretiens : ${g.interview.count} / ${esc(g.objectives?.interview || '—')} · Propositions : ${g.proposal.count} / ${esc(g.objectives?.proposal || '—')}</p>${btn(tr('Campagne'), 'open:campaign:' + g.key, 'arrow')}</div>`).join('');
        return b;
    }
    function comparisonTable(groups, num, drill) { return `<div class="stat-table-scroll"><table class="data-table"><thead><tr><th>${tr("Groupe")}</th><th>${tr("Envois")}</th><th>${tr("Réponses")}</th><th>${tr("Entretiens")}</th><th>${tr("Propositions")}</th></tr></thead><tbody>${(groups || []).map(g => `<tr><td>${esc(g.label)}</td><td>${g.sent} ${drill(g.sentIds)}</td>${['reply', 'interview', 'proposal'].map(k => `<td>${g[k].count}/${g[k].denominator}<small>${g[k].rate == null ? 'N.C.' : num(g[k].rate) + ' %'}</small>${drill(g[k].ids)}</td>`).join('')}</tr>`).join('')}</tbody></table></div>`; }
    function statDrill(w, i) { let v = statDrills.get(w)?.[i] || [], ids = Array.isArray(v) ? v : v.trend.slice(0, v.until + 1).flatMap(x => x.ids); const known = new Map(); for (const k of Object.keys(singular))
        for (const o of db[k])
            known.set(o.id, [k, o]); const rows = [...new Set(ids)].map(id => known.get(id)).filter(Boolean); let page = 0, size = 50; const d = labDialog(tr('Données sources'), '<div data-stat-sources></div>'); function show() { let n = Math.max(1, Math.ceil(rows.length / size)); page = Math.max(0, Math.min(n - 1, page)); let x = d.querySelector('[data-stat-sources]'); x.innerHTML = `<p>${rows.length} ${tr('Éléments correspondant à l’indicateur')}</p>${rows.slice(page * size, (page + 1) * size).map(([k, o]) => `<button class="lab-btn source-row" data-open-kind="${singular[k]}" data-open-id="${esc(o.id)}">${esc(o.name || o.title || person(o))} · ${esc(o.status || o.date || '')}</button>`).join('')}<div class="row"><button class="lab-btn" data-stat-prev ${page === 0 ? 'disabled' : ''}>${tr('Précédent')}</button><small>${page + 1}/${n}</small><button class="lab-btn" data-stat-next ${page + 1 >= n ? 'disabled' : ''}>${tr('Suivant')}</button></div>`; x.querySelectorAll('[data-open-id]').forEach(x => x.onclick = () => { d.close(); openWin(x.dataset.openKind, x.dataset.openId); }); x.querySelector('[data-stat-prev]').onclick = () => { page--; show(); }; x.querySelector('[data-stat-next]').onclick = () => { page++; show(); }; } show(); }
    function trendPanel(w, s, drill) { let kind = Object.hasOwn(s.trends || {}, w.statTrendKind) ? w.statTrendKind : 'companies', data = s.trends?.[kind]; if (!data)
        return ''; let a = data.months || [], pages = Math.max(1, Math.ceil(a.length / 25)), p = Math.max(1, Math.min(pages, Number(w.statTrendPage) || 1)); w.statTrendPage = String(p); let max = Math.max(1, data.dated || 0); return `<h3>${tr('Évolution cumulée')}</h3><p class="hint">${tr('Fiches sélectionnées par date métier ou de création ; ce graphique ne reconstitue pas les états historiques.')}</p><select data-change="statTrendKind:${w.id}">${Object.keys(s.trends).map(k => `<option value="${k}" ${kind === k ? 'selected' : ''}>${esc(tr(dashboardLabels[k] || k))}</option>`).join('')}</select><div class="stat-groups" data-stat-trend>${a.slice((p - 1) * 25, p * 25).map((o, j) => `<div class="stat-group"><div class="row wrap"><span class="grow">${esc(o.label)}</span><b>+${o.count} · ${o.cumulative}</b>${drill(o.ids, tr('Mois'))}${drill({ trend: a, until: (p - 1) * 25 + j }, tr('Cumul'))}</div><div class="stat-track"><div style="width:${100 * o.cumulative / max}%"></div></div></div>`).join('') || empty(tr('Aucune donnée'))}</div><div class="row">${p > 1 ? btn(tr('Précédent'), 'stat-trend-page:' + w.id + ':' + (p - 1), 'arrow') : ''}<small>${p}/${pages}</small>${p < pages ? btn(tr('Suivant'), 'stat-trend-page:' + w.id + ':' + (p + 1), 'arrow') : ''}</div>${data.unknownIds.length ? `<p>${data.unknownIds.length} ${tr('Sans date exploitable')} ${drill(data.unknownIds)}</p>` : ''}`; }
    async function businessAction(a, b, c, d, el) { if (a === 'milestone') {
        milestoneDialog(b, c);
        return true;
    } if (a === 'agenda-add') {
        showModal({ kind: 'form', formKind: 'task', date: b, ...(c ? { campaign: c } : {}) });
        return true;
    } if (['agenda-mode', 'agenda-step', 'agenda-today', 'agenda-open-day'].includes(a)) {
        let w = getActual(b);
        if (w) {
            if (a === 'agenda-open-day') {
                w.agendaMode = 'day';
                w.agendaDate = c;
            }
            else if (a === 'agenda-mode')
                w.agendaMode = c;
            else if (a === 'agenda-today')
                w.agendaDate = profileDay();
            else {
                let anchor = dparse(w.agendaDate || profileDay()), n = Number(c), mode = w.agendaMode || 'month';
                w.agendaDate = dstr(mode === 'month' ? new Date(Date.UTC(anchor.getUTCFullYear(), anchor.getUTCMonth() + n, 1)) : dadd(anchor, n * (mode === 'week' ? 7 : 1)));
            }
            render();
        }
        return true;
    } if (a === 'campaign-stat') {
        openWin('statistics');
        let w = wins().find(x => x.kind === 'statistics');
        if (w) {
            w.statCampaign = b;
            w.statTab = 'campaigns';
            render();
        }
        return true;
    } if (a === 'stat-trend-page') {
        let w = getActual(b);
        if (w) {
            w.statTrendPage = c;
            render();
        }
        return true;
    } if (a === 'stat-refresh') {
        invalidateStatistics();
        render();
        return true;
    } if (a === 'stat-drill') {
        statDrill(b, Number(c));
        return true;
    } if (['stat-tab', 'stat-unit', 'stat-reset'].includes(a)) {
        let w = getActual(b);
        if (w) {
            if (a === 'stat-tab')
                w.statTab = c;
            else if (a === 'stat-unit')
                w.statUnit = c;
            else
                for (let k of ['From', 'To', 'Company', 'Campaign', 'Sector', 'Tag', 'Location', 'Status', 'Archived'])
                    w['stat' + k] = '';
            render();
        }
        return true;
    } return false; }
    document.addEventListener('submit', e => { let f = e.target; if (!f.dataset.statsForm)
        return; e.preventDefault(); let w = getActual(f.dataset.statsForm); if (w) {
        let fd = new FormData(f);
        for (const k of ['From', 'To', 'Company', 'Campaign', 'Sector', 'Tag', 'Location', 'Status'])
            w['stat' + k] = String(fd.get(k) || '').trim();
        w.statArchived = fd.has('Archived') ? 'true' : '';
        render();
    } });
    document.addEventListener('dragstart', e => { let t = e.target.closest('[data-task-drag]'); if (t)
        e.dataTransfer.setData('application/x-corpodex-task', t.dataset.taskDrag); });
    document.addEventListener('dragover', e => { if (e.target.closest('[data-agenda-day]') && e.dataTransfer.types.includes('application/x-corpodex-task'))
        e.preventDefault(); });
    document.addEventListener('drop', async (e) => { let cell = e.target.closest('[data-agenda-day]'); if (!cell)
        return; let id = e.dataTransfer.getData('application/x-corpodex-task'), t = get('tasks', id); if (!t)
        return; e.preventDefault(); try {
        await api('tasks/' + id, 'PATCH', { rev: t.rev, date: cell.dataset.agendaDay });
        await refreshData();
        toast(tr('Échéance modifiée'));
    }
    catch (e) {
        onError(e);
    } });
    // External signals are optional; the internal reminder remains authoritative.
    // This browser-only signal does not need push, a service worker or local storage.
    let seenNotices = new Set(), noticePolling = false;
    function seedNotices() { for (const n of reminderNotices)
        seenNotices.add(n.id); }
    async function pollSignals() {
        if (noticePolling || !loaded)
            return;
        noticePolling = true;
        try {
            const status = await api('notifications/status');
            const n = await api('reminders');
            if (!Array.isArray(n))
                return;
            for (const a of n) {
                if (seenNotices.has(a.id))
                    continue;
                if (a.obsolete || a.readAt || a.snoozeUntil || status.browserNotices !== true) {
                    seenNotices.add(a.id);
                    continue;
                }
                if (status.quiet === true)
                    continue;
                if (typeof Notification !== 'undefined' && Notification.permission === 'granted') {
                    try {
                        new Notification('Corpodex', { body: 'Un rappel est disponible dans votre espace.', tag: 'corpodex-' + a.id });
                    }
                    catch (e) { }
                }
                seenNotices.add(a.id);
            }
        }
        catch (e) { }
        finally {
            noticePolling = false;
        }
    }
    async function notificationSettings() {
        const status = await api('notifications/status');
        let p = await api('preferences');
        const perm = typeof Notification === 'undefined' ? 'indisponible' : Notification.permission;
        const d = labDialog('Notifications', `<form id="notification-settings"><h3>${tr("Canaux")}</h3><p>${tr("Les rappels internes restent disponibles.")}</p><label><input type="checkbox" name="browserNotices" ${p.browserNotices === true ? 'checked' : ''}> Signal navigateur (session ouverte)</label><button type="button" class="lab-btn" id="ask-browser-notice">${tr("Autorisation navigateur")}</button><p class="lab-hint" id="browser-notice-status">État : ${esc(perm)}</p><label><input type="checkbox" name="mailEnabled" ${p.mailEnabled === true ? 'checked' : ''}> ${tr("E-mail via la messagerie locale")}</label><p class="lab-hint">Transport serveur : ${status.localMailAvailable ? 'autorisé' : 'non configuré'}. Remises au transport : ${Number(status.sent || 0)} ; incertaines : ${Number(status.uncertain || 0)}. Aucun contenu professionnel envoyé. Pas de renvoi automatique d’un rappel ancien ou incertain.</p><label>${tr("Adresse de destination")}<input type="email" name="mailAddress" maxlength="254" value="${esc(p.mailAddress || '')}"></label><h3>${tr("Tranquillité")}</h3><label><input type="checkbox" name="quietEnabled" ${p.quietEnabled === true ? 'checked' : ''}> ${tr("Différer les signaux externes")}</label><label>${tr("De")}<input type="time" name="quietStart" value="${esc(p.quietStart || '22:00')}"></label><label>À<input type="time" name="quietEnd" value="${esc(p.quietEnd || '07:00')}"></label><p class="lab-hint">Fuseau du profil ; les notifications internes ne sont jamais bloquées.</p><button class="lab-btn" type="submit">${tr("Enregistrer")}</button></form>`);
        d.querySelector('#ask-browser-notice').onclick = async () => { if (typeof Notification === 'undefined') {
            d.querySelector('#browser-notice-status').textContent = 'Notifications indisponibles';
            return;
        } try {
            d.querySelector('#browser-notice-status').textContent = 'État : ' + await Notification.requestPermission();
        }
        catch (e) {
            d.querySelector('#browser-notice-status').textContent = 'Autorisation indisponible';
        } };
        d.querySelector('form').onsubmit = async (e) => { e.preventDefault(); const f = new FormData(e.target), b = e.target.querySelector('[type=submit]'); b.disabled = true; try {
            clearTimeout(prefTimer);
            if (prefBusy)
                throw Error('Enregistrement du Bureau en cours : réessayer.');
            await savePreferences();
            p = await api('preferences');
            for (const k of ['browserNotices', 'mailEnabled', 'quietEnabled'])
                p[k] = f.has(k);
            for (const k of ['mailAddress', 'quietStart', 'quietEnd'])
                p[k] = String(f.get(k) || '').trim();
            preferences = await api('preferences', 'PATCH', p);
            lastPref = JSON.stringify(prefBody());
            d.close();
            render();
            toast(tr('Notifications enregistrées'));
            pollSignals();
        }
        catch (e) {
            d.querySelector('.lab-error').textContent = e.message;
            b.disabled = false;
        } };
    }
    document.addEventListener('change', e => { let id = e.target.dataset.agendaDate; if (!id)
        return; let w = getActual(id); if (w && /^\d{4}-\d{2}-\d{2}$/.test(e.target.value)) {
        w.agendaDate = e.target.value;
        render();
    } });
    // Preview the exact immutable version, not an arbitrary external URL. Text
    // is escaped, images are fetched from the authenticated same-origin route.
    async function previewFile(id, rev) {
        const p = await api('docs/' + encodeURIComponent(id) + '/preview' + (rev ? '?version=' + Number(rev) : ''));
        const url = apiBase + 'docs/' + encodeURIComponent(id) + '/file?version=' + Number(p.fileRev), states = { pending: 'Extraction en attente. Actualise dans quelques instants.', unsupported: 'Aperçu textuel indisponible pour ce format.', error: 'Extraction impossible ; le fichier original reste disponible.', limited: 'Texte tronqué à la limite de sécurité.', ready: 'Texte extrait localement.' };
        const d = labDialog(p.title || tr('Document'), `<p>${esc(p.filename)} · ${tr('Version')} ${Number(p.fileRev)}</p><p class="lab-hint">${esc(tr(states[p.state] || 'État inconnu'))}</p><div class="row wrap"><a class="file-link" href="${esc(url)}">${tr('Télécharger cette version')}</a><button type="button" class="lab-btn" data-preview-refresh>${tr('Actualiser')}</button></div>${p.pdfVisual ? `<section class="pdf-viewer"><div class="row wrap"><button type="button" class="lab-btn" data-pdf-prev>${tr('Précédent')}</button><label>${tr('Page')} <input type="number" min="1" max="10000" step="1" value="1" data-pdf-page></label><button type="button" class="lab-btn" data-pdf-next>${tr('Suivant')}</button><label>${tr('Zoom')} <select data-pdf-zoom><option value="fit">${tr('Ajuster')}</option><option value="100">100 %</option><option value="150">150 %</option></select></label></div><p data-pdf-status role="status"></p><div class="pdf-scroll"><img class="pdf-sheet" alt="${tr('Aperçu du document')}" hidden></div></section>` : ''}${p.officeVisual ? `<section class="office-viewer"><div data-office-view role="status">${tr("Chargement…")}</div></section>` : ''}${p.image ? `<img class="doc-preview-image" src="${esc(url + '&image=1')}" alt="${tr('Aperçu du document')}">` : p.text ? `<details ${p.pdfVisual || p.officeVisual ? '' : 'open'}><summary>${tr('Texte extrait')}</summary><pre class="doc-preview-text">${esc(p.text)}</pre></details>` : empty(tr('Aucun texte disponible'))}`);
        d.querySelector('[data-preview-refresh]').onclick = () => previewFile(id, p.fileRev).catch(onError);
        if (p.officeVisual) {
            const view = d.querySelector('[data-office-view]');
            api('docs/' + encodeURIComponent(id) + '/office-preview?version=' + Number(p.fileRev)).then(o => { if (d.isConnected)
                officeViewer(view, o); }).catch(() => { if (d.isConnected) {
                view.textContent = tr('Aperçu Office indisponible ; télécharger l’original ou consulter le texte extrait.');
                d.querySelector('details')?.setAttribute('open', '');
            } });
        }
        if (p.pdfVisual) {
            const input = d.querySelector('[data-pdf-page]'), img = d.querySelector('.pdf-sheet'), status = d.querySelector('[data-pdf-status]'), prev = d.querySelector('[data-pdf-prev]'), next = d.querySelector('[data-pdf-next]');
            let page = 1, request = 0;
            function load(n) { n = Number(n); if (!Number.isInteger(n) || n < 1 || n > 10000) {
                input.value = String(page);
                return;
            } page = n; input.value = String(n); let token = ++request; prev.disabled = true; next.disabled = true; input.disabled = true; status.textContent = tr('Rendu en cours…'); img.hidden = true; img.onload = () => { if (token !== request || !d.isConnected)
                return; status.textContent = ''; img.hidden = false; prev.disabled = page <= 1; next.disabled = page >= 10000; input.disabled = false; }; img.onerror = () => { if (token !== request || !d.isConnected)
                return; status.textContent = tr('Page indisponible, fin du document ou isolation inactive.'); prev.disabled = page <= 1; next.disabled = true; input.disabled = false; }; img.src = apiBase + 'docs/' + encodeURIComponent(id) + '/pdf-page?version=' + Number(p.fileRev) + '&page=' + n; }
            prev.onclick = () => load(page - 1);
            next.onclick = () => load(page + 1);
            input.onchange = () => load(input.value);
            d.querySelector('[data-pdf-zoom]').onchange = e => { img.style.width = e.target.value === 'fit' ? '100%' : e.target.value + '%'; img.style.maxWidth = e.target.value === 'fit' ? '100%' : 'none'; };
            load(1);
        }
    }
    function officeViewer(target, data) {
        // The server returns structural text only; render fixed tags, escaped values,
        // never styles/URLs or HTML from the original document.
        const strings = { docx: 'Document Word', xlsx: 'Classeur Excel', pptx: 'Présentation PowerPoint' }, fmt = data.format;
        if (!Object.hasOwn(strings, fmt) || !Array.isArray(data.sections) || !data.sections.length) {
            target.textContent = tr('Aperçu Office indisponible ; télécharger l’original ou consulter le texte extrait.');
            return;
        }
        const label = sec => fmt === 'pptx' ? tr('Diapositive') + ' ' + String(sec.name) : String(sec.name || tr('Document'));
        function run(r) { let t = esc(r.text || ''); if (r.bold)
            t = '<b>' + t + '</b>'; if (r.italic)
            t = '<em>' + t + '</em>'; if (r.underline)
            t = '<u>' + t + '</u>'; return t; }
        function col(i) { let s = ''; while (i > 0) {
            i--;
            s = String.fromCharCode(65 + i % 26) + s;
            i = Math.floor(i / 26);
        } return s; }
        function grid(rows, sheet) { let width = Math.min(32, Math.max(1, ...rows.map(r => Math.max(0, ...r.cells.map((c, i) => sheet ? Number(c.column) || 0 : i + 1))))); return `<div class="office-table-scroll"><table class="office-table">${sheet ? '<thead><tr><th></th>' + Array.from({ length: width }, (_, i) => '<th>' + col(i + 1) + '</th>').join('') + '</tr></thead>' : ''}<tbody>${rows.map((r, i) => { let cells = new Map(r.cells.map((c, j) => [sheet ? Number(c.column) : j + 1, c])); return '<tr>' + (sheet ? '<th>' + esc(r.number || i + 1) + '</th>' : '') + Array.from({ length: width }, (_, j) => { let c = cells.get(j + 1); return '<td>' + esc(c?.text || '') + (c?.formula ? `<small class="office-formula" title="${tr('Valeur mémorisée, formule non exécutée')}">ƒx</small>` : '') + '</td>'; }).join('') + '</tr>'; }).join('')}</tbody></table></div>`; }
        function blocks(b) { return (b || []).map(x => { if (x.kind === 'table')
            return grid(x.rows || [], false); let level = Math.min(6, Math.max(0, Number(x.level) || 0)), tag = level ? 'h' + level : 'p'; return '<' + tag + '>' + (x.runs || []).map(run).join('') + '</' + tag + '>'; }).join(''); }
        target.innerHTML = `<p class="hint">${tr(strings[fmt])} · ${tr('Aperçu structuré en lecture seule, sans mise en page originale.')}${data.limited ? ' · ' + tr('Aperçu limité') : ''}</p>${fmt === 'xlsx' ? `<label>${tr('Feuille')} <select data-office-section>${data.sections.map((sec, i) => `<option value="${i}">${esc(label(sec))}</option>`).join('')}</select></label>` : fmt === 'pptx' ? `<label>${tr('Diapositive')} <select data-office-section>${data.sections.map((sec, i) => `<option value="${i}">${esc(label(sec))}</option>`).join('')}</select></label>` : ''}<div data-office-content></div>${fmt === 'xlsx' ? `<p class="hint">${tr('Valeurs mémorisées ; aucune formule ni conversion de format numérique exécutée.')}</p>` : ''}`;
        function show(i) { let sec = data.sections[i]; if (!sec)
            return; target.querySelector('[data-office-content]').innerHTML = fmt === 'xlsx' ? grid(sec.rows || [], true) : `<article class="office-page ${fmt === 'pptx' ? 'office-slide' : ''}">${blocks(sec.blocks)}</article>`; }
        target.querySelector('[data-office-section]')?.addEventListener('change', e => show(Number(e.target.value)));
        show(0);
    }
    async function documentVersions(id) { const v = await api('docs/' + id + '/versions'); const seen = new Set(), a = v.filter(x => x.fileRev && !seen.has(x.fileRev) && seen.add(x.fileRev)); const d = labDialog(tr('Versions documentaires'), a.map(x => `<div class="lab-session"><div><b>Version ${Number(x.fileRev)}</b><small>${esc(x.filename)} · ${esc(x.updated || '')}</small></div><div class="row"><button type="button" class="lab-btn" data-doc-preview="${Number(x.fileRev)}">${tr("Aperçu")}</button><button type="button" class="lab-btn" data-doc-restore="${Number(x.fileRev)}">${tr("Restaurer")}</button><a class="file-link" href="${apiBase + 'docs/' + id + '/file?version=' + Number(x.fileRev)}">Original</a></div></div>`).join('') || empty(tr('Aucune version'))); d.querySelectorAll('[data-doc-preview]').forEach(x => x.onclick = () => previewFile(id, Number(x.dataset.docPreview)).catch(onError)); d.querySelectorAll('[data-doc-restore]').forEach(x => x.onclick = async () => { if (!confirm(tr('Créer une nouvelle version à partir de celle-ci ?')))
        return; try {
        let o = await api('docs/' + id);
        await api('docs/' + id + '/restore-file-version', 'POST', { rev: o.rev, fileRev: Number(x.dataset.docRestore) });
        d.close();
        await refreshData();
    }
    catch (e) {
        onError(e);
    } }); }
    // An idle tab must not extend authentication merely by polling or receiving SSE.
    let lastInteraction = 0;
    function markInteraction(e) { if (!loaded || !e.isTrusted || document.hidden || Date.now() - lastInteraction < 60000)
        return; lastInteraction = Date.now(); api('session/activity', 'POST', {}).catch(() => { }); }
    document.addEventListener('pointerdown', markInteraction, { passive: true });
    document.addEventListener('keydown', markInteraction);
    // Reports use the selection from the rendered Chronos window, including exact
    // revisions. The server verifies each revision before generating the report.
    const chronoExportSelections = new Map();
    function saveReportBlob(blob, name) { const u = URL.createObjectURL(blob), a = document.createElement('a'); a.href = u; a.download = name; document.body.append(a); a.click(); a.remove(); setTimeout(() => URL.revokeObjectURL(u), 3000); }
    async function fetchReport(route, data, name) { const r = await fetch(apiBase + route, { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrf }, credentials: 'same-origin', cache: 'no-store', body: JSON.stringify(data) }); if (r.status === 401) {
        location.reload();
        return;
    } if (!r.ok)
        throw Error((await r.json()).error || 'Export refusé'); saveReportBlob(await r.blob(), name); }
    function recordExport(k, id) { const o = get(collection[k], id); if (!o)
        return; const d = labDialog(tr('Exporter la fiche'), `<p>Archive autonome des éléments directement associés et de leurs versions, avec documents originaux et manifeste. Les autres fiches ne sont pas développées intégralement.</p><form><label><input type="checkbox" name="encrypted"> Chiffrer l’archive (.cdx)</label><label>Mot de passe (si chiffrée)<input type="password" name="password" minlength="12" maxlength="256" autocomplete="new-password"></label><label>${tr("Confirmer")}<input type="password" name="confirmation" minlength="12" maxlength="256" autocomplete="new-password"></label><p class="hint">Sans chiffrement, toute personne ayant accès à l’archive pourra consulter son contenu. Les archives de fiches ne sont pas des sauvegardes restaurables.</p><button class="lab-btn" type="submit">${tr("Télécharger")}</button></form>`); labForm(d, async (fd) => { const enc = fd.has('encrypted'), pw = enc ? String(fd.get('password')) : ''; if (enc && (pw.length < 12 || pw !== fd.get('confirmation')))
        throw Error('Mot de passe trop court ou confirmation différente'); await fetchReport('reports/record', { kind: collection[k], id, rev: o.rev, password: pw }, 'Corpodex_Fiche.' + (enc ? 'cdx' : 'zip')); d.close(); toast(tr('Archive de fiche générée')); }); }
    function graphExportSVG(w) { const box = document.querySelector('.window[data-win="' + w.id + '"] [data-graph="' + w.id + '"]'), source = box?.querySelector('svg'); if (!source)
        throw Error('Graphe indisponible'); const ns = 'http://www.w3.org/2000/svg', create = (name, attrs = {}) => { const n = document.createElementNS(ns, name); for (const [k, v] of Object.entries(attrs))
        n.setAttribute(k, String(v)); return n; }; const root = create('svg', { xmlns: ns, width: 600, height: 480, viewBox: '0 0 600 480' }), bg = st().dark ? '#152b30' : '#f3f6f7', ink = st().dark ? '#e7f2ef' : '#18323a'; root.append(create('rect', { x: 0, y: 0, width: 600, height: 480, fill: bg })); const text = (x, y, t, size = 10) => { const a = create('text', { x, y, fill: ink, 'font-size': size, 'font-family': 'sans-serif' }); a.textContent = t; return a; }; root.append(text(12, 18, 'Corpodex — Constellation', 14)); root.append(text(12, 34, `${w.target ? companyName(w.target) || person(pe(w.target)) || 'Vue contextuelle' : 'Réseau global'} · ${w.graphLayer || 'all'} · profondeur ${w.graphDepth || '1'}`.slice(0, 100))); root.append(text(12, 47, `${box.dataset.shown}/${box.dataset.total} nœuds affichés · ${box.dataset.hidden || 0} repliés · p. ${box.dataset.page || 1}/${box.dataset.pages || 1} · ${new Date().toISOString().slice(0, 19)} UTC`)); const frame = create('svg', { x: 0, y: 52, width: 600, height: 380, viewBox: '0 0 600 380', overflow: 'hidden' }); const allowed = new Set(['g', 'line', 'circle', 'text', 'title']); const attrs = new Set(['transform', 'x', 'y', 'x1', 'y1', 'x2', 'y2', 'r', 'cx', 'cy', 'text-anchor', 'font-size', 'stroke-width', 'stroke-dasharray']); function clone(n) { if (!allowed.has(n.localName))
        return null; const a = create(n.localName); for (const at of n.attributes)
        if (attrs.has(at.name))
            a.setAttribute(at.name, at.value); for (const p of ['fill', 'stroke'])
        if (n.hasAttribute(p))
            a.setAttribute(p, getComputedStyle(n).getPropertyValue(p)); if (n.localName === 'text') {
        a.setAttribute('font-family', 'sans-serif');
        a.textContent = n.textContent;
    }
    else if (n.localName === 'title')
        a.textContent = n.textContent;
    else
        for (const c of n.children) {
            const q = clone(c);
            if (q)
                a.append(q);
        } return a; } for (const c of source.children) {
        const q = clone(c);
        if (q)
            frame.append(q);
    } root.append(frame); root.append(text(12, 450, 'Continu : rattachement actuel · Pointillé : échange historique')); root.append(text(12, 464, 'Ocre : relation interentreprises déclarée · Vue affichée, cadrage actuel')); return new XMLSerializer().serializeToString(root); }
    async function graphExport(w, format) { const svg = graphExportSVG(w); if (format === 'svg') {
        saveReportBlob(new Blob([svg], { type: 'image/svg+xml;charset=utf-8' }), 'Corpodex_Constellation.svg');
        return;
    } const image = new Image(); image.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg); await image.decode(); const canvas = document.createElement('canvas'); canvas.width = 1200; canvas.height = 960; canvas.getContext('2d').drawImage(image, 0, 0, 1200, 960); if (format === 'png') {
        const png = await new Promise((resolve, reject) => canvas.toBlob(b => b ? resolve(b) : reject(Error('Génération PNG impossible')), 'image/png'));
        saveReportBlob(png, 'Corpodex_Constellation.png');
        return;
    } if (format !== 'pdf')
        throw Error('Format inconnu'); const jpg = Uint8Array.from(atob(canvas.toDataURL('image/jpeg', .95).split(',')[1]), c => c.charCodeAt(0)), encoder = new TextEncoder(), chunks = [], offsets = [0]; let len = 0; const put = (s) => { const b = typeof s === 'string' ? encoder.encode(s) : s; chunks.push(b); len += b.length; }; const obj = (body) => { offsets.push(len); put((offsets.length - 1) + ' 0 obj\n'); for (const v of body)
        put(v); put('\nendobj\n'); }; put('%PDF-1.4\n'); obj(['<< /Type /Catalog /Pages 2 0 R >>']); obj(['<< /Type /Pages /Count 1 /Kids [3 0 R] >>']); obj(['<< /Type /Page /Parent 2 0 R /MediaBox [0 0 842 595] /Resources << /XObject << /Graph 4 0 R >> >> /Contents 5 0 R >>']); obj([`<< /Type /XObject /Subtype /Image /Width 1200 /Height 960 /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length ${jpg.length} >>\nstream\n`, jpg, '\nendstream']); const draw = 'q 687.5 0 0 550 77.25 22.5 cm /Graph Do Q\n'; obj([`<< /Length ${draw.length} >>\nstream\n${draw}endstream`]); const xref = len; put(`xref\n0 ${offsets.length}\n0000000000 65535 f \n`); for (const off of offsets.slice(1))
        put(String(off).padStart(10, '0') + ' 00000 n \n'); put(`trailer\n<< /Size ${offsets.length} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`); saveReportBlob(new Blob(chunks, { type: 'application/pdf' }), 'Corpodex_Constellation.pdf'); }
    async function reportAction(a, b, c, d) { if (!['record-export', 'chrono-export', 'graph-export'].includes(a))
        return false; try {
        if (a === 'record-export') {
            recordExport(b, c);
            return true;
        }
        const w = wins().find(x => x.id === b);
        if (!w)
            throw Error('Fenêtre introuvable');
        if (!confirm(tr('Le fichier exporté contient des informations privées non chiffrées. Continuer ?')))
            return true;
        if (a === 'chrono-export') {
            const selection = chronoExportSelections.get(b);
            if (!selection)
                throw Error('Sélection indisponible');
            await fetchReport('reports/chronos', { ...selection, format: c }, 'Corpodex_Chronos.' + c);
        }
        else
            await graphExport(w, c);
        toast(tr('Export généré'));
    }
    catch (e) {
        onError(e);
    } return true; }
    // dev.6: independent advanced search window, stored criteria and explicit match origin.
    const advancedCache = new Map(), advancedPending = new Set();
    let advancedEpoch = 0;
    function invalidateAdvanced() { advancedEpoch++; advancedCache.clear(); advancedPending.clear(); }
    const savedSearches = () => Array.isArray(preferences.savedSearches) ? preferences.savedSearches.filter(x => x && typeof x.id === 'string' && /^[a-zA-Z0-9_-]{1,80}$/.test(x.id) && typeof x.name === 'string' && typeof x.query === 'string').slice(0, 40) : [];
    function searchViewTitle(w) { return savedSearches().find(x => x.id === w.target)?.name || 'Recherche avancée'; }
    function criteriaFor(w) { return new URLSearchParams(w.searchCriteria ?? savedSearches().find(x => x.id === w.target)?.query ?? ''); }
    const searchSources = { current: 'Fiche actuelle', history: 'Ancienne révision', related: 'Relation directe', document: 'Contenu du document' };
    function searchSnippet(s) { return String(s || '').split(/(\[[^\[\]]{1,160}\])/g).map(x => x.startsWith('[') && x.endsWith(']') ? '<mark>' + esc(x.slice(1, -1)) + '</mark>' : esc(x)).join(''); }
    function advancedRows(o) { return (o.approximate ? `<p class="hint">Correspondance approximative : ${esc((o.suggestedTerms || []).join(', '))}</p>` : '') + ((o.results || []).map(r => `<div class="app-card search-hit"><div class="row"><b class="grow">${esc(r.title || 'Sans intitulé')}</b><small>${esc(labels[singular[r.kind]] || r.kind)}${r.state === 'archived' ? ' · Archivé' : ''}</small></div><div class="row wrap">${btn(tr('Ouvrir la fiche'), 'open:' + singular[r.kind] + ':' + r.id, 'arrow')}</div>${(r.matches || []).map(m => `<div class="search-match"><small>${esc(searchSources[m.source] || m.source)}${m.source === 'history' ? ' · r' + Number(m.rev) : m.source === 'document' ? ' · fichier v' + Number(m.fileRev) : ''}</small>${m.snippet ? `<p>${searchSnippet(m.snippet)}</p>` : ''}${m.source === 'history' ? btn(tr('Voir cette révision'), 'search-version:' + r.kind + ':' + r.id + ':' + Number(m.rev)) : m.source === 'document' ? btn(tr('Voir le document'), 'search-doc:' + r.id + ':' + Number(m.fileRev)) : ''}</div>`).join('')}</div>`).join('') || empty(tr('Aucun résultat'))); }
    function advancedSearchContent(w) {
        let p = criteriaFor(w), key = p.toString();
        let result = advancedCache.get(key);
        if (!result && !advancedPending.has(key)) {
            let epoch = advancedEpoch;
            advancedPending.add(key);
            api('search/advanced?' + key).then(o => { if (epoch === advancedEpoch) {
                if (advancedCache.size >= 50)
                    advancedCache.delete(advancedCache.keys().next().value);
                advancedCache.set(key, o);
                rememberScroll();
                render();
            } }).catch(e => { if (epoch === advancedEpoch) {
                advancedCache.set(key, { error: e.message });
                render();
            } }).finally(() => { if (epoch === advancedEpoch)
                advancedPending.delete(key); });
        }
        const check = (name, text, def = false) => `<label class="row search-check"><input type="checkbox" name="${name}" ${(p.has(name) ? p.get(name) === '1' : def) ? 'checked' : ''}>${esc(text)}</label>`;
        const multi = (name, text, a) => `<label>${esc(text)}<select name="${name}" multiple size="3">${a.map(([v, t]) => `<option value="${esc(v)}" ${p.getAll(name).includes(v) ? 'selected' : ''}>${esc(t)}</option>`).join('')}</select></label>`;
        const records = (k, fn) => db[k].filter(x => x.state !== 'trash').map(x => [x.id, fn(x)]).sort((a, b) => a[1].localeCompare(b[1]));
        const tags = [...new Set(Object.keys(singular).flatMap(k => db[k].flatMap(x => [...(x.tags || []), x.tag].filter(Boolean))))].sort();
        const statuses = [...new Set(Object.keys(singular).flatMap(k => db[k].flatMap(x => [x.status, x.publication, x.interest].filter(Boolean))))].sort();
        const sortOpts = [['relevance', 'Pertinence'], ['name', 'Alphabétique'], ['date', 'Date métier / création'], ['updated', 'Modification'], ['kind', 'Type']];
        const saved = savedSearches();
        return header(searchViewTitle(w), tr('Recherche transversale · critères enregistrables')) + `<form data-advanced-form="${esc(w.id)}"><label>${tr("Texte ou phrase exacte entre guillemets")}<input name="q" type="search" maxlength="512" value="${esc(p.get('q') || '')}"></label><details ${['kind', 'company', 'contact', 'campaign', 'tag', 'status', 'from', 'to'].some(k => p.has(k)) ? 'open' : ''}><summary>Filtres (choix multiples)</summary><div class="search-facets">${multi('kind', 'Types', Object.entries(singular).map(([k, v]) => [k, labels[v]]))}${multi('company', 'Entreprises', records('companies', x => x.name))}${multi('contact', 'Contacts', records('contacts', person))}${multi('campaign', 'Campagnes', records('campaigns', x => x.title))}${multi('tag', 'Tags', tags.map(x => [x, x]))}${multi('status', 'États métier', statuses.map(x => [x, x]))}<label>${tr("Du")}<input type="date" name="from" value="${esc(p.get('from') || '')}"></label><label>${tr("Au")}<input type="date" name="to" value="${esc(p.get('to') || '')}"></label></div></details><div class="row wrap">${check('archived', 'Archives')}${check('history', 'Versions')}${check('documents', 'Documents', true)}${check('related', 'Relations', true)}</div><label>${tr("Tri")}<select name="sort">${sortOpts.map(([v, t]) => `<option value="${v}" ${(p.get('sort') || 'relevance') === v ? 'selected' : ''}>${t}</option>`).join('')}</select></label><div class="row wrap"><button class="btn primary" type="submit">${ico('search')} Rechercher</button>${btn(tr('Enregistrer les critères'), 'save-search:' + w.id, 'plus')}${btn(tr('Réinitialiser'), 'reset-search:' + w.id, 'reset')}</div></form><details ${saved.length ? 'open' : ''}><summary>Recherches enregistrées (${saved.length})</summary>${saved.map(x => `<div class="row wrap"><button type="button" class="lab-btn grow" data-a="open:searchview:${esc(x.id)}">${esc(x.name)}</button>${btn(isPinned('searchview', x.id) ? tr('Désépingler') : tr('Épingler'), 'pin:searchview:' + x.id)}${btn(tr('Supprimer'), 'delete-search:' + x.id)}</div>`).join('') || empty(tr('Aucune recherche enregistrée'))}</details><div class="search-results-advanced">${result?.error ? `<p role="alert">${esc(result.error)}</p>` : result ? `<p class="hint">${result.results.length} résultat(s)${result.truncated ? ' · Plus de résultats : préciser les critères' : ''} · jusqu’à six correspondances par fiche</p>` + advancedRows(result) : '<p role="status">Recherche en cours…</p>'}</div>`;
    }
    function readAdvancedForm(form) { let fd = new FormData(form), p = new URLSearchParams(); for (const [k, v] of fd.entries())
        if (v && typeof v === 'string' && !['archived', 'history', 'documents', 'related'].includes(k))
            p.append(k, v); for (const n of ['archived', 'history', 'documents', 'related'])
        p.set(n, fd.has(n) ? '1' : '0'); return p.toString(); }
    function advancedApply(w, form) { let q = readAdvancedForm(form); if (q.length > 1900) {
        toast(tr('Trop de critères sélectionnés'));
        return false;
    } recordSearch(form.elements.q?.value || ''); w.searchCriteria = q; w.scroll = 0; advancedCache.delete(q); render(); return true; }
    function commandRows(q) { let term = q.slice(1).trim().toLowerCase(); return modules.filter(x => x[1].toLowerCase().includes(term) || tr(x[1]).toLowerCase().includes(term)).map(([k, l, i]) => `<button class="command-result" data-a="module:${k}">${ico(i)}<span class="grow">${tr('Ouvrir')} ${esc(tr(l))}</span></button>`).join('') || empty(tr('Aucune commande applicative')); }
    async function advancedAction(a, b, c, d) { if (a === 'open-advanced') {
        let q = modal?.q || '';
        let w = openWin('searchview');
        if (q && !q.startsWith('>')) {
            w.searchCriteria = new URLSearchParams({ q }).toString();
            render();
        }
        return true;
    } if (a === 'search-version') {
        try {
            let v = await api(b + '/' + c + '/versions');
            let x = v.find(x => Number(x.rev) === Number(d));
            if (!x)
                throw Error('Révision introuvable');
            labDialog('Révision ' + Number(d), `<p class="hint">${tr("Version historique en lecture seule")}</p><pre class="pre">${esc(JSON.stringify(x, null, 2))}</pre>`);
        }
        catch (e) {
            onError(e);
        }
        return true;
    } if (a === 'reset-search') {
        let w = getActual(b);
        if (w) {
            w.searchCriteria = '';
            render();
        }
        return true;
    } if (a === 'save-search') {
        let w = getActual(b);
        if (!w)
            return true;
        let form = document.querySelector('[data-advanced-form="' + w.id + '"]');
        let q = form ? readAdvancedForm(form) : criteriaFor(w).toString();
        if (q.length > 1900) {
            toast(tr('Trop de critères'));
            return true;
        }
        let dlg = labDialog(tr('Enregistrer une recherche'), '<form><label>Nom<input name="name" required maxlength="80"></label><p class="hint">Seuls les critères sont conservés, pas les résultats.</p><button class="lab-btn primary" type="submit">Enregistrer</button></form>');
        labForm(dlg, async (fd) => { let name = String(fd.get('name') || '').trim(); if (!name)
            throw Error('Nom obligatoire'); let list = savedSearches(); if (list.length >= 40)
            throw Error('Limite de 40 recherches'); let id = crypto.randomUUID?.() || ('search-' + Date.now()); preferences.savedSearches = [...list, { id, name, query: q }]; dlg.close(); await savePreferences(); render(); });
        return true;
    } if (a === 'delete-search') {
        if (confirm(tr('Supprimer ces critères enregistrés ?'))) {
            preferences.savedSearches = savedSearches().filter(x => x.id !== b);
            st().pins = st().pins.filter(x => !(x.k === 'searchview' && x.id === b));
            await savePreferences();
            render();
        }
        return true;
    } return false; }
    document.addEventListener('submit', e => { let f = e.target; if (!f.dataset.advancedForm)
        return; e.preventDefault(); let w = getActual(f.dataset.advancedForm); if (w)
        advancedApply(w, f); });
    // Editable local reference lists. The database stores original literal labels;
    // custom presentation never rewrites an immutable historical revision.
    const catalogDefaults = { tags: [], eventTypes: types, taskTypes: ['Relance', 'Rendez-vous', 'Tâche'], documentKinds: ['CV', 'Lettre', 'Portfolio', 'Formulaire', 'Contrat', 'Compte rendu', 'Autre'], relationTypes: ['Maison mère', 'Filiale', 'Partenaire', 'Client', 'Fournisseur'], contracts: ['CDI', 'CDD', 'Stage', 'Alternance', 'Indépendant', 'Autre'], channels: ['E-mail', 'Site carrières', 'LinkedIn', 'Cabinet', 'Autre'], sectors: [], sources: [] };
    const catalogLabels = { tags: 'Étiquettes', eventTypes: 'Types d’événements', taskTypes: 'Types d’actions', documentKinds: 'Catégories documentaires', relationTypes: 'Relations interentreprises', contracts: 'Contrats', channels: 'Canaux de candidature', sectors: 'Secteurs', sources: 'Sources d’annonces' };
    function catalogItems(kind) { return (Array.isArray(preferences.catalogs?.[kind]) ? preferences.catalogs[kind] : []).filter(o => o && typeof o.name === 'string'); }
    function catalogNames(kind, extra = []) { return [...new Set([...(catalogDefaults[kind] || []), ...catalogItems(kind).map(x => x.name), ...extra].filter(Boolean))].sort((a, b) => a.localeCompare(b, 'fr', { sensitivity: 'base' })); }
    function allTags() { return catalogNames('tags', Object.keys(singular).flatMap(k => db[k].flatMap(x => [x.tag, ...(x.tags || [])]))); }
    function catalogColor(kind, name, fallback = '#7b9b8b') { let c = catalogItems(kind).find(x => x.name === name)?.color; return /^#[0-9a-f]{6}$/i.test(c || '') ? c : fallback; }
    function tagChips(o) { if (!o)
        return ''; let values = [...new Set([o.tag, ...(o.tags || [])].filter(Boolean))]; return values.length ? `<div class="tag-chips">${values.map(t => `<span class="tag-chip" style="--tag:${catalogColor('tags', t)}">${esc(t)}</span>`).join('')}</div>` : ''; }
    async function saveProfilePatch(patch) {
        // Serialize profile writes from the same browser. On another browser's
        // revision conflict, the API still refuses the write rather than guessing.
        await savePreferences();
        while (prefFlight)
            await prefFlight;
        clearTimeout(prefTimer);
        const before = prefBody();
        prefBusy = true;
        prefFlight = (async () => { try {
            let current = await api('preferences');
            let result = await api('preferences', 'PATCH', { ...current, ...patch, rev: current.rev });
            let newer = prefBody(), stored = { ...result };
            delete stored.rev;
            preferences = result;
            lastPref = JSON.stringify(stored);
            for (let k of Object.keys(newer))
                if (JSON.stringify(newer[k]) !== JSON.stringify(before[k]) && !Object.hasOwn(patch, k)) {
                    preferences[k] = newer[k];
                    prefPending = true;
                }
            return result;
        }
        finally {
            prefBusy = false;
            prefFlight = null;
            if (prefPending) {
                prefPending = false;
                queuePrefs();
            }
        } })();
        return prefFlight;
    }
    function referencePanel(kind = 'tags') { let entries = catalogItems(kind), names = kind === 'tags' ? allTags() : catalogNames(kind, kind === 'eventTypes' ? db.events.map(x => x.type) : kind === 'taskTypes' ? db.tasks.map(x => x.type) : kind === 'documentKinds' ? db.docs.map(x => x.kind) : []); let d = labDialog(tr('Référentiels'), `<label>${tr("Référentiel")}<select id="catalog-kind">${Object.entries(catalogLabels).map(([k, v]) => `<option value="${k}" ${k === kind ? 'selected' : ''}>${esc(v)}</option>`).join('')}</select></label><p class="hint">Les libellés historiques sont conservés. Une couleur ou une icône peut être modifiée sans changer les fiches.</p><div class="catalog-list">${names.map(n => `<div class="lab-session"><span class="grow"><span class="tag-chip" style="--tag:${catalogColor(kind, n)}">${esc(n)}</span></span><button type="button" class="lab-btn" data-cat-edit="${esc(n)}">${tr("Configurer")}</button></div>`).join('') || empty(tr('Aucun libellé'))}</div><form><label>${tr("Nouveau libellé / libellé à personnaliser")}<input name="name" maxlength="160" required></label><label>${tr("Couleur")}<input name="color" type="color" value="#7b9b8b"></label><label>${tr("Icône")}<select name="icon">${['', 'note', 'mail', 'phone', 'people', 'time', 'calendar', 'brief', 'folder', 'building', 'graph', 'check', 'star'].map(i => `<option value="${i}">${esc(i || 'Automatique')}</option>`).join('')}</select></label><button type="submit" class="lab-btn primary">${tr("Enregistrer")}</button></form>${kind === 'tags' ? '<button type="button" class="lab-btn" id="tag-merge">Fusionner des étiquettes</button>' : ''}`); d.querySelector('#catalog-kind').onchange = e => referencePanel(e.target.value); d.querySelectorAll('[data-cat-edit]').forEach(x => x.onclick = () => { let n = x.dataset.catEdit, o = entries.find(x => x.name === n); let f = d.querySelector('form'); f.elements.name.value = n; f.elements.color.value = o?.color || '#7b9b8b'; f.elements.icon.value = o?.icon || ''; f.elements.name.focus(); }); labForm(d, async (fd) => { let name = String(fd.get('name')).trim(); if (!name)
        throw Error('Libellé obligatoire'); let list = catalogItems(kind).filter(x => x.name !== name); list.push({ name, color: String(fd.get('color')), icon: String(fd.get('icon')) }); await saveProfilePatch({ catalogs: { ...(preferences.catalogs || {}), [kind]: list } }); referencePanel(kind); render(); }); if (kind === 'tags')
        d.querySelector('#tag-merge').onclick = tagMergeDialog; }
    function tagMergeDialog() { let tags = allTags(), d = labDialog(tr('Fusion des étiquettes'), `<form><label>${tr("Étiquette à remplacer")}<select name="from" required>${options(tags, '', 'Choisir', x => x, x => x)}</select></label><label>${tr("Étiquette conservée")}<select name="to" required>${options(tags, '', 'Choisir', x => x, x => x)}</select></label><p class="hint">Les fiches actives et archivées non absorbées seront révisées. Les anciennes versions restent intactes.</p><button class="lab-btn primary" type="submit">${tr("Fusionner")}</button></form>`); labForm(d, async (fd) => { if (!confirm(tr('Fusionner ces étiquettes dans les fiches actuelles ?')))
        return; await savePreferences(); let p = await api('preferences'); let r = await api('catalogs/merge-tags', 'POST', { from: fd.get('from'), to: fd.get('to'), rev: p.rev }); preferences = await api('preferences'); lastPref = JSON.stringify(prefBody()); d.close(); await refreshData(); toast(r.changed + ' fiche(s) révisée(s)'); }); }
    // Notes use a conservative plain-text Markdown subset. Raw HTML is never
    // interpreted and external images, embeds and non-http links are not allowed.
    function noteLink(raw) { try {
        let u = new URL(raw);
        return ['http:', 'https:'].includes(u.protocol) && !u.username && !u.password ? u.href : '';
    }
    catch (e) {
        return '';
    } }
    // A small bounded parser for the established text syntax. All literals are
    // escaped; only fixed formatting tags and credential-free HTTP(S) links are
    // emitted. Nested emphasis is parsed with an explicit stack, not regex HTML.
    function inlineNote(text, table = false, allowLinks = true) {
        text = String(text);
        let stack = [{ mark: '', tag: '', out: [], size: 0 }], i = 0;
        function put(v) { let f = stack[stack.length - 1]; f.out.push(v); f.size += v.length; }
        function flush(mark, tag) { let f = stack[stack.length - 1]; if (f.mark === mark) {
            stack.pop();
            put(f.size ? '<' + tag + '>' + f.out.join('') + '</' + tag + '>' : esc(mark + mark));
            return;
        } if (stack.length >= 13) {
            put(esc(mark));
            return;
        } stack.push({ mark, tag, out: [], size: 0 }); }
        while (i < text.length) {
            let c = text[i];
            if (c === '\\' && i + 1 < text.length) {
                let n = text[i + 1];
                if (table && n === 'n') {
                    put('<br>');
                    i += 2;
                    continue;
                }
                if ('\\*_`[]()|#>-.'.includes(n)) {
                    put(esc(n));
                    i += 2;
                    continue;
                }
            }
            if (allowLinks && c === '[') {
                let m = text.slice(i, i + 2305).match(/^\[((?:\\.|[^\]\\\n]){1,250})\]\((https?:\/\/[^\s)]{1,2048})\)/);
                let u = m && noteLink(m[2]);
                if (u) {
                    put('<a href="' + esc(u) + '" target="_blank" rel="noopener noreferrer">' + inlineNote(m[1], table, false) + '</a>');
                    i += m[0].length;
                    continue;
                }
            }
            if (c === '`') {
                let end = text.indexOf('`', i + 1);
                if (end > i + 1 && end - i <= 2048) {
                    put('<code>' + esc(text.slice(i + 1, end)) + '</code>');
                    i = end + 1;
                    continue;
                }
            }
            if (c === '*') {
                let end = i;
                while (text[end] === '*')
                    end++;
                let left = end - i;
                if (left > 3) {
                    put(esc(text.slice(i, end)));
                    i = end;
                    continue;
                }
                while (left) {
                    let top = stack[stack.length - 1].mark;
                    let mark = top === '**' && left >= 2 ? '**' : top === '*' && (left === 1 || left === 3) ? '*' : left >= 2 ? '**' : '*';
                    flush(mark, mark === '**' ? 'b' : 'em');
                    left -= mark.length;
                }
                i = end;
                continue;
            }
            if (c === '_' && text[i + 1] === '_') {
                flush('__', 'u');
                i += 2;
                continue;
            }
            // Batch literal stretches so the parser remains linear in note length.
            let end = i + 1;
            while (end < text.length && !['\\', '[', '`', '*', '_'].includes(text[end]))
                end++;
            put(esc(text.slice(i, end)));
            i = end;
        }
        // An unmatched delimiter stays literal, including nested balanced content.
        while (stack.length > 1) {
            let f = stack.pop();
            put(esc(f.mark) + f.out.join(''));
        }
        return stack[0].out.join('');
    }
    function splitNoteCells(line) { let a = ['']; for (let i = 1; i < line.length - 1; i++) {
        let c = line[i];
        if (c === '\\' && i + 1 < line.length - 1) {
            a[a.length - 1] += c + line[++i];
        }
        else if (c === '|')
            a.push('');
        else
            a[a.length - 1] += c;
    } return a; }
    function noteLiteral(text) { return String(text).replace(/[\\*_`\[\]|]/g, '\\$&'); }
    function noteParagraph(text) { return text.replace(/^(#{1,3}\s|>\s|[-*]\s|\d+\.\s)/gm, m => m[0] === '0' || /^\d/.test(m) ? m.replace('.', '\\.') : '\\' + m); }
    function richNote(value) { let text = String(value || ''); if (!text)
        return ''; let lines = text.replace(/\r\n?/g, '\n').split('\n'), out = [], list = ''; const end = () => { if (list) {
        out.push('</' + list + '>');
        list = '';
    } }; for (let i = 0; i < lines.length; i++) {
        let l = lines[i], m = l.match(/^(#{1,3})\s+(.+)$/);
        if (m) {
            end();
            out.push(`<h${m[1].length + 2}>${inlineNote(m[2])}</h${m[1].length + 2}>`);
            continue;
        }
        if (/^\|.*\|$/.test(l) && /^\|[\s:|-]+\|$/.test(lines[i + 1] || '')) {
            end();
            let cells = x => splitNoteCells(x).slice(0, 20).map(c => inlineNote(c.trim(), true));
            out.push('<div class="note-table"><table><thead><tr>' + cells(l).map(c => '<th>' + c + '</th>').join('') + '</tr></thead><tbody>');
            i++;
            while (i + 1 < lines.length && /^\|.*\|$/.test(lines[i + 1]))
                out.push('<tr>' + cells(lines[++i]).map(c => '<td>' + c + '</td>').join('') + '</tr>');
            out.push('</tbody></table></div>');
            continue;
        }
        m = l.match(/^\s*(?:([-*])|(\d+)\.)\s+(.+)$/);
        if (m) {
            let k = m[2] ? 'ol' : 'ul';
            if (k !== list) {
                end();
                list = k;
                out.push('<' + k + '>');
            }
            let c = m[3].match(/^\[([ xX])\]\s*(.*)$/);
            out.push('<li>' + (c ? (c[1] === ' ' ? '☐ ' : '☑ ') + inlineNote(c[2]) : inlineNote(m[3])) + '</li>');
            continue;
        }
        end();
        if (l.startsWith('> '))
            out.push('<blockquote>' + inlineNote(l.slice(2)) + '</blockquote>');
        else
            out.push(l ? '<p>' + inlineNote(l) + '</p>' : '<div class="note-break"></div>');
    } end(); return out.join(''); }
    function richEditor(name, label, value = '', req = false) { return `<div class="rich-editor"><label>${esc(tr(label))}${req ? ' *' : ''}</label><div class="rich-tools" role="toolbar" aria-label="${tr("Mise en forme")}">${[['bold', 'B'], ['italic', 'I'], ['underline', 'U'], ['heading', 'H'], ['list', '•'], ['ordered', '1.'], ['check', '☐'], ['quote', '❝'], ['link', 'Lien'], ['table', 'Tableau'], ['undo', '↶'], ['redo', '↷'], ['visual', 'Édition visuelle'], ['preview', 'Aperçu']].map(([k, t]) => `<button type="button" class="lab-btn" data-rich="${k}" title="${esc(tr(k === 'undo' ? 'Annuler la mise en forme' : k === 'redo' ? 'Rétablir la mise en forme' : k))}">${esc(tr(t))}</button>`).join('')}</div><textarea name="${name}" ${req ? 'required' : ''} aria-label="${esc(label)}">${esc(value)}</textarea><div class="rich-visual rich-note" contenteditable="true" role="textbox" aria-multiline="true" aria-label="${esc(label)}" spellcheck="true" hidden></div><div class="rich-preview rich-note" hidden></div></div>`; }
    // A visual editor is an optional view of the existing restricted note syntax.
    // Pasted and dropped HTML is never accepted. No editable HTML is sent to the API.
    function visualMarkdown(root) {
        const inline = n => { if (n.nodeType === 3)
            return noteLiteral(n.nodeValue || ''); if (n.nodeType !== 1)
            return ''; let k = n.localName; if (['script', 'style', 'iframe', 'object', 'img', 'svg', 'video', 'audio', 'embed', 'template'].includes(k))
            return ''; if (k === 'br')
            return '\n'; let t = [...n.childNodes].map(inline).join(''); if (k === 'b' || k === 'strong')
            return t ? '**' + t + '**' : ''; if (k === 'i' || k === 'em')
            return t ? '*' + t + '*' : ''; if (k === 'u')
            return t ? '__' + t + '__' : ''; if (k === 'code') {
            let raw = n.textContent || '';
            return raw && !raw.includes('`') && !raw.includes('\n') ? '`' + raw + '`' : t;
        } if (k === 'a') {
            let u = noteLink(n.getAttribute('href') || '');
            return u && t ? '[' + t + '](' + u.replace(/\)/g, '%29') + ')' : t;
        } if (k === 'span') {
            let st = n.style;
            if (st.fontWeight === 'bold' || Number(st.fontWeight) >= 600)
                t = '**' + t + '**';
            if (st.fontStyle === 'italic')
                t = '*' + t + '*';
            if (st.textDecorationLine.includes('underline') || st.textDecoration.includes('underline'))
                t = '__' + t + '__';
        } return t; };
        const block = n => { if (n.nodeType === 3)
            return n.nodeValue || ''; if (n.nodeType !== 1)
            return ''; let k = n.localName; if (k === 'br' || n.classList.contains('note-break'))
            return ''; if (/^h[1-6]$/.test(k))
            return '#'.repeat(Math.max(1, Math.min(3, Number(k[1]) - 2))) + ' ' + [...n.childNodes].map(inline).join(''); if (k === 'blockquote')
            return inline(n).split('\n').map(l => '> ' + l).join('\n'); if (k === 'ol' || k === 'ul')
            return [...n.children].filter(x => x.localName === 'li').map((x, i) => { let t = inline(x).replace(/^☐ /, '[ ] ').replace(/^☑ /, '[x] '); return (k === 'ol' ? (i + 1) + '. ' : '- ') + t.replace(/\n/g, ' '); }).join('\n'); let table = k === 'table' ? n : k === 'div' && n.classList.contains('note-table') ? n.querySelector('table') : null; if (table) {
            let rows = [...table.rows].slice(0, 200).map(r => [...r.cells].slice(0, 20).map(c => inline(c).replace(/\n/g, '\\n')));
            if (!rows.length)
                return '';
            let width = Math.max(...rows.map(r => r.length)), line = r => '| ' + Array.from({ length: width }, (_, i) => r[i] || '').join(' | ') + ' |';
            return [line(rows[0]), line(Array(width).fill('---')), ...rows.slice(1).map(line)].join('\n');
        } ; return noteParagraph(inline(n)); };
        // Top-level inline nodes in Chromium's contenteditable belong to the same line.
        let out = [], buf = '';
        for (const n of root.childNodes) {
            if (n.nodeType === 1 && (/^(p|div|h[1-6]|ul|ol|blockquote|table)$/.test(n.localName))) {
                if (buf) {
                    out.push(noteParagraph(buf));
                    buf = '';
                }
                out.push(block(n));
            }
            else
                buf += inline(n);
        }
        if (buf)
            out.push(noteParagraph(buf));
        return out.join('\n').replace(/\r/g, '');
    }
    function syncVisual(root) { let t = root.querySelector('textarea'), v = root.querySelector('.rich-visual'); if (v.hidden)
        return; let next = visualMarkdown(v); if (next.length > 1000000) {
        v.innerHTML = richNote(t.value);
        toast(tr('Note trop volumineuse'));
        return;
    } if (t.value !== next) {
        t.value = next;
        t.dispatchEvent(new Event('input', { bubbles: true }));
    } }
    const richUndo = new WeakMap(), richRedo = new WeakMap(), richVisualStart = new WeakMap();
    const richHistorySnapshot = t => [t.value, t.selectionStart, t.selectionEnd];
    function richPush(map, t, q) { let a = map.get(t) || []; a.push(q); while (a.length > 30 || a.length > 1 && a.reduce((n, x) => n + x[0].length, 0) > 2000000)
        a.shift(); map.set(t, a); }
    function richReplay(t, redo) { let from = redo ? richRedo : richUndo, to = redo ? richUndo : richRedo, a = from.get(t) || []; if (!a.length)
        return; richPush(to, t, richHistorySnapshot(t)); let q = a.pop(); t.value = q[0]; t.focus(); t.setSelectionRange(q[1], q[2]); t.dispatchEvent(new Event('input', { bubbles: true })); let p = t.closest('.rich-editor').querySelector('.rich-preview'); if (!p.hidden)
        p.innerHTML = richNote(t.value); }
    document.addEventListener('mousedown', e => { if (e.target.closest('[data-rich]')?.closest('.rich-editor')?.querySelector('.rich-visual:not([hidden])'))
        e.preventDefault(); }, true);
    for (const type of ['paste', 'drop', 'dragover'])
        document.addEventListener(type, e => { let v = e.target.closest('.rich-visual'); if (!v)
            return; e.preventDefault(); e.stopPropagation(); if (type === 'paste') {
            let txt = (e.clipboardData?.getData('text/plain') || '').slice(0, 1000000);
            document.execCommand('insertText', false, txt);
            syncVisual(v.closest('.rich-editor'));
        } }, true);
    document.addEventListener('beforeinput', e => { if (e.isTrusted && e.target.matches('.rich-editor textarea') && !['historyUndo', 'historyRedo'].includes(e.inputType)) {
        richPush(richUndo, e.target, richHistorySnapshot(e.target));
        richRedo.delete(e.target);
    } if (e.target.closest('.rich-visual') && ['insertFromPaste', 'insertFromDrop', 'insertFromYank'].includes(e.inputType))
        e.preventDefault(); }, true);
    document.addEventListener('keydown', e => { let t = e.target; if (!t.matches?.('.rich-editor textarea') || !(e.ctrlKey || e.metaKey) || e.altKey)
        return; let k = e.key.toLowerCase(); if (k === 'z' || k === 'y') {
        e.preventDefault();
        e.stopPropagation();
        richReplay(t, k === 'y' || e.shiftKey);
    } }, true);
    document.addEventListener('input', e => { if (e.target.matches('.rich-visual'))
        syncVisual(e.target.closest('.rich-editor')); }, true);
    document.addEventListener('click', e => { if (e.target.closest('.rich-visual a')) {
        e.preventDefault();
        return;
    } let b = e.target.closest('[data-rich]'); if (!b)
        return; e.preventDefault(); e.stopPropagation(); let root = b.closest('.rich-editor'), t = root.querySelector('textarea'), p = root.querySelector('.rich-preview'), v = root.querySelector('.rich-visual'), k = b.dataset.rich; if (k === 'visual') {
        if (v.hidden) {
            richVisualStart.set(t, richHistorySnapshot(t));
            v.innerHTML = richNote(t.value);
            v.hidden = false;
            t.hidden = true;
            p.hidden = true;
            v.focus();
            b.textContent = tr('Syntaxe texte');
        }
        else {
            let q = richVisualStart.get(t);
            if (q && q[0] !== t.value) {
                richPush(richUndo, t, q);
                richRedo.delete(t);
            }
            richVisualStart.delete(t);
            v.hidden = true;
            t.hidden = false;
            b.textContent = tr('Édition visuelle');
            t.focus();
        }
        return;
    } if (k === 'preview') {
        p.hidden = !p.hidden;
        p.innerHTML = richNote(t.value);
        return;
    } if (!v.hidden) {
        v.focus();
        let cmds = { bold: 'bold', italic: 'italic', underline: 'underline', heading: 'formatBlock', list: 'insertUnorderedList', ordered: 'insertOrderedList', quote: 'formatBlock', undo: 'undo', redo: 'redo' };
        if (k === 'link') {
            let u = prompt('URL http(s)');
            if (!u || !noteLink(u))
                return;
            document.execCommand('createLink', false, noteLink(u));
        }
        else if (k === 'check')
            document.execCommand('insertText', false, '☐ ');
        else if (k === 'table')
            document.execCommand('insertHTML', false, '<div class="note-table"><table><thead><tr><th>Colonne 1</th><th>Colonne 2</th></tr></thead><tbody><tr><td>Texte</td><td> </td></tr></tbody></table></div><p><br></p>');
        else if (cmds[k])
            document.execCommand(cmds[k], false, k === 'heading' ? 'h4' : k === 'quote' ? 'blockquote' : null);
        syncVisual(root);
        return;
    } if (k === 'undo' || k === 'redo') {
        richReplay(t, k === 'redo');
        return;
    } let a = t.selectionStart, z = t.selectionEnd, sel = t.value.slice(a, z), wrap = { bold: ['**', '**'], italic: ['*', '*'], underline: ['__', '__'], heading: ['\n## ', '\n'], list: ['\n- ', ''], ordered: ['\n1. ', ''], check: ['\n- [ ] ', ''], quote: ['\n> ', ''] }; let add; if (k === 'link') {
        let u = prompt('URL http(s)');
        if (!u || !noteLink(u))
            return;
        add = '[' + (sel || 'Lien') + '](' + u + ')';
    }
    else if (k === 'table')
        add = '\n| Colonne 1 | Colonne 2 |\n| --- | --- |\n| ' + (sel || 'Texte') + ' |  |\n';
    else if (wrap[k])
        add = wrap[k][0] + sel + wrap[k][1];
    else
        return; richPush(richUndo, t, [t.value, a, z]); richRedo.delete(t); t.setRangeText(add, a, z, 'end'); t.focus(); t.dispatchEvent(new Event('input', { bubbles: true })); if (!p.hidden)
        p.innerHTML = richNote(t.value); }, true);
    // Drafts are stored on the profile server with independent revision checks.
    let draftTimer = 0;
    const draftStates = new WeakMap();
    function draftFields(form) { let fd = new FormData(form), o = {}; for (const [k, v] of fd.entries()) {
        if (typeof v === 'string')
            o[k] = v;
    } for (const k of ['phones', 'emails', 'contacts', 'campaigns', 'tags', 'companies', 'offers', 'apps', 'events', 'tasks'])
        if (form.elements.namedItem(k))
            o[k] = fd.getAll(k).map(String).filter(Boolean); return Object.assign(o, coordinateFields(form)); }
    function applyDraftFields(form, fields) { for (let key of ['phones', 'emails']) {
        let wrap = form.querySelector('[data-repeat="' + key + '"][data-coordinate]');
        if (!wrap || !Array.isArray(fields?.[key]))
            continue;
        wrap.querySelectorAll('.repeatline').forEach(x => x.remove());
        let map = coordinateLabelMap(fields[key === 'phones' ? 'phoneLabels' : 'emailLabels'] || []);
        for (let v of fields[key].length ? fields[key] : [''])
            wrap.insertAdjacentHTML('beforeend', coordinateLine(key, v, map.get(v) || ''));
    } for (const [k, v] of Object.entries(fields || {})) {
        if (['phones', 'emails', 'phoneLabels', 'emailLabels'].includes(k) && form.querySelector('[data-coordinate]'))
            continue;
        if (typeof v !== 'string' && !Array.isArray(v))
            continue;
        let items = [...form.elements].filter(x => x.name === k && x.type !== 'file' && x.type !== 'password');
        if (!items.length)
            continue;
        if (Array.isArray(v) && items[0].closest('.repeat')) {
            let repeat = items[0].closest('.repeat');
            repeat.querySelectorAll('.repeatline').forEach(x => x.remove());
            for (const value of (v.length ? v : [''])) {
                let div = document.createElement('div');
                div.className = 'repeatline';
                let input = document.createElement('input');
                input.name = k;
                input.value = String(value);
                div.append(input);
                div.insertAdjacentHTML('beforeend', ib('close', tr('Supprimer la ligne'), 'remove-repeat'));
                repeat.append(div);
            }
        }
        else if (items[0].multiple) {
            for (const op of items[0].options)
                op.selected = v.includes(op.value);
        }
        else
            items[0].value = Array.isArray(v) ? v[0] || '' : v;
    } for (let root of form.querySelectorAll('.rich-editor')) {
        let t = root.querySelector('textarea'), v = root.querySelector('.rich-visual');
        if (v && !v.hidden)
            v.innerHTML = richNote(t.value);
    } }
    async function initDraft(m) { if (m.kind !== 'form')
        return; let form = $('#edit-form'); if (!form)
        return; let key = collection[m.formKind] + ':' + (m.id || 'new'), base = m.id ? get(collection[m.formKind], m.id)?.rev || 0 : 0, state = { key, base, original: m.id ? structuredClone(get(collection[m.formKind], m.id)) : null, rev: 0, ready: false, dirty: false, busy: null, removed: false }; draftStates.set(m, state); let bar = document.createElement('div'); bar.className = 'draft-status'; bar.innerHTML = '<span data-draft-message>Chargement du brouillon…</span>'; form.prepend(bar); try {
        let r = await api('draft?key=' + encodeURIComponent(key));
        if (modal !== m || state.removed)
            return;
        state.rev = Number(r.rev) || 0;
        state.ready = true;
        if (state.rev) {
            let stale = Number(r.baseRev) !== base;
            bar.innerHTML = `<span data-draft-message>${stale ? 'Brouillon issu d’une ancienne révision — comparer avant reprise.' : 'Brouillon serveur disponible.'}</span><button type="button" class="lab-btn" data-draft-restore>${tr("Reprendre")}</button><button type="button" class="lab-btn" data-draft-discard>${tr("Écarter")}</button>`;
            state.waiting = true;
            bar.querySelector('[data-draft-restore]').onclick = () => { if (stale && !confirm(tr('Reprendre ce brouillon sur la version actuelle ? Vérifie les différences avant validation.')))
                return; if (state.dirty && !confirm(tr('Remplacer les saisies actuelles par le brouillon ?')))
                return; applyDraftFields(form, r.fields); state.waiting = false; state.dirty = true; bar.querySelectorAll('button').forEach(x => x.remove()); draftSave(m, form); };
            bar.querySelector('[data-draft-discard]').onclick = async () => { try {
                await clearDraft(m);
                state.removed = false;
                state.waiting = false;
                state.rev = 0;
                bar.querySelectorAll('button').forEach(x => x.remove());
                bar.querySelector('[data-draft-message]').textContent = 'Brouillon écarté.';
            }
            catch (e) {
                onError(e);
            } };
        }
        else
            bar.querySelector('[data-draft-message]').textContent = 'Brouillon enregistré automatiquement sur le serveur.';
        if (state.dirty && !state.waiting)
            draftSave(m, form);
    }
    catch (e) {
        bar.querySelector('[data-draft-message]').textContent = 'Brouillon indisponible : ' + e.message;
    } }
    async function draftSave(m, form) { let s = draftStates.get(m); if (!s || !s.ready || s.removed || s.waiting || !s.dirty)
        return; if (s.busy) {
        s.again = true;
        return s.busy;
    } let fields = draftFields(form); s.dirty = false; s.busy = (async () => { try {
        let r = await api('draft?key=' + encodeURIComponent(s.key), 'PATCH', { rev: s.rev, baseRev: s.base, fields });
        s.rev = Number(r.rev);
        let msg = form.querySelector('[data-draft-message]');
        if (msg)
            msg.textContent = 'Brouillon enregistré sur le serveur.';
    }
    catch (e) {
        s.dirty = true;
        let msg = form.querySelector('[data-draft-message]');
        if (msg)
            msg.textContent = 'Brouillon non enregistré : ' + e.message;
        if (e.message.includes('révision'))
            s.waiting = true;
    }
    finally {
        s.busy = null;
        if (s.again) {
            s.again = false;
            draftSave(m, form);
        }
    } })(); return s.busy; }
    function scheduleDraft(form) { let m = modal, s = m && draftStates.get(m); if (!s)
        return; s.dirty = true; clearTimeout(draftTimer); draftTimer = setTimeout(() => draftSave(m, form), 700); for (let root of form.querySelectorAll('.rich-editor'))
        if (!root.querySelector('.rich-preview').hidden)
            root.querySelector('.rich-preview').innerHTML = richNote(root.querySelector('textarea').value); }
    async function clearDraft(m) { let s = draftStates.get(m); if (!s)
        return; s.removed = true; clearTimeout(draftTimer); if (s.busy)
        await s.busy; if (s.rev)
        await api('draft?key=' + encodeURIComponent(s.key), 'DELETE', { rev: s.rev }); s.rev = 0; }
    function retainDraftBeforeClose() { let m = modal, form = $('#edit-form'); if (m && form) {
        clearTimeout(draftTimer);
        draftSave(m, form);
    } }
    document.addEventListener('input', e => { let f = e.target.closest('#edit-form'); if (f)
        scheduleDraft(f); });
    document.addEventListener('change', e => { let f = e.target.closest('#edit-form'); if (f)
        scheduleDraft(f); });
    // Explicit file history restore and safe external contact actions.
    function contactValues(values, kind, labels = []) { let map = coordinateLabelMap(labels); return (values || []).map(v => { let href = kind === 'tel' && /^[+0-9().\s-]{3,30}$/.test(v) ? 'tel:' + v.replace(/[^+0-9]/g, '') : kind === 'mail' && /^[^\s@<>]+@[^\s@<>]+\.[^\s@<>]+$/.test(v) ? 'mailto:' + encodeURIComponent(v).replace('%40', '@') : ''; return `<div class="contact-value"><span>${map.has(v) ? `<small>${esc(map.get(v))} · </small>` : ''}${esc(v)}</span>${href ? `<a href="${esc(href)}" class="file-link">${tr("Ouvrir")}</a>` : ''}<button type="button" class="lab-btn" data-copy-value="${esc(v)}">${tr("Copier")}</button></div>`; }).join('') || '—'; }
    document.addEventListener('click', e => { let x = e.target.closest('[data-copy-value]'); if (!x)
        return; e.stopPropagation(); navigator.clipboard?.writeText(x.dataset.copyValue).then(() => toast(tr('Copié'))).catch(() => toast(tr('Copie indisponible'))); }, true);
    async function purgeDialog(k, id) { let o = get(collection[k], id); if (!o || o.state !== 'trash')
        return; let body = { kind: collection[k], id, rev: o.rev }; let r = await api('purge/challenge', 'POST', body); let d = labDialog(tr('Suppression définitive'), `<p>Les versions de cette fiche seront supprimées. Les sauvegardes antérieures peuvent encore la contenir.</p><p><strong>${esc(r.word)}</strong></p><form><label>${tr("Recopier le code")}<input name="word" autocomplete="off" required></label><button type="submit" class="lab-btn danger">${tr("Supprimer définitivement")}</button></form>`); labForm(d, async (fd) => { await api('purge', 'POST', { ...body, word: fd.get('word') }); d.close(); await refreshData(); toast(tr('Fiche supprimée')); }); }
    async function historyDialog(k, id) { let v = await api(collection[k] + '/' + id + '/versions'); if (!v.length)
        return; let revs = [...v].sort((a, b) => b.rev - a.rev); let d = labDialog(tr('Versions et comparaison'), `<div class="row wrap"><label>${tr("Version précédente")}<select id="history-left">${revs.map((o, i) => `<option value="${o.rev}" ${i === Math.min(1, revs.length - 1) ? 'selected' : ''}>r${o.rev} · ${esc(o.updated)}</option>`).join('')}</select></label><label>${tr("Version comparée")}<select id="history-right">${revs.map((o, i) => `<option value="${o.rev}" ${i === 0 ? 'selected' : ''}>r${o.rev} · ${esc(o.updated)}</option>`).join('')}</select></label></div><div id="history-compare"></div>`); let show = () => { let a = revs.find(x => x.rev === Number(d.querySelector('#history-left').value)), b = revs.find(x => x.rev === Number(d.querySelector('#history-right').value)); let keys = [...new Set([...Object.keys(a), ...Object.keys(b)])].filter(k => !['rev', 'updated', 'created', 'id', 'colors', 'logo'].includes(k) && JSON.stringify(a[k]) !== JSON.stringify(b[k])); d.querySelector('#history-compare').innerHTML = keys.length ? keys.map(k => `<h3>${esc(textFields[k]?.find?.(f => f[0] === k)?.[1] || k)}</h3><div class="history-diff"><pre>${esc(Array.isArray(a[k]) ? a[k].join('\n') : a[k] ?? '')}</pre><pre>${esc(Array.isArray(b[k]) ? b[k].join('\n') : b[k] ?? '')}</pre></div>`).join('') : '<p>Aucune différence.</p>'; }; d.querySelectorAll('select').forEach(x => x.onchange = show); show(); }
    async function loadOfferRevisions(m) { if (m.formKind !== 'app')
        return; let form = $('#edit-form'), offer = form?.elements.offer, select = form?.elements.offerVersion; if (!offer || !select)
        return; let original = m.id ? get('apps', m.id) : null; let update = async () => { let id = offer.value, old = select.value; select.disabled = true; select.innerHTML = '<option value="">Version actuelle</option>'; if (!id)
        return; try {
        let v = await api('offers/' + id + '/versions');
        if (offer.value !== id || modal !== m)
            return;
        let wanted = original?.offer === id ? original.offerVersion : old;
        select.innerHTML = '<option value="">Version actuelle</option>' + v.map(x => `<option value="${x.rev}" ${String(x.rev) === String(wanted) ? 'selected' : ''}>r${x.rev} — ${esc(x.updated)}</option>`).join('');
        select.disabled = Boolean(original && original.status !== 'Brouillon' && original.offer === id);
    }
    catch (e) {
        onError(e);
    } }; offer.addEventListener('change', update); await update(); }
    async function completionAction(a, b, c, d, el) { if (a === 'reference-panel') {
        referencePanel();
        return true;
    } if (a === 'record-purge') {
        purgeDialog(b, c).catch(onError);
        return true;
    } if (a === 'history-record') {
        historyDialog(b, c).catch(onError);
        return true;
    } if (a === 'directory-page' || a === 'directory-clear' || a === 'directory-category') {
        let w = getActual(b);
        if (w) {
            if (a === 'directory-category') {
                try {
                    w.dirFacet = decodeURIComponent(c);
                    w.dirPage = '1';
                }
                catch {
                    return true;
                }
            }
            else if (a === 'directory-page')
                w.dirPage = String(Math.max(1, Number(w.dirPage || 1) + Number(c)));
            else {
                for (let k of Object.keys(w).filter(k => k.startsWith('dir') && k !== 'dirSize'))
                    delete w[k];
                w.filter = '';
            }
            render();
        }
        return true;
    } return false; }
    const dayms = 86400000, dayISO = t => new Date(t).toISOString().slice(0, 10);
    function chronoNavigate(w, move) { let scale = w.chronoScale || 'all'; if (scale === 'all' && move === 'anchor') {
        w.chronoFrom = w.chronoTo = '';
        return;
    } let t = Date.parse((move === 'today' ? profileDay() : w.chronoAnchor || w.chronoFrom || profileDay()) + 'T00:00:00Z'); if (!Number.isFinite(t))
        return; let dir = move === 'prev' ? -1 : move === 'next' ? 1 : 0; if (scale === 'all')
        scale = w.chronoScale = 'month'; let a = new Date(t), b; if (scale === 'custom') {
        let lo = Date.parse(w.chronoFrom || ''), hi = Date.parse(w.chronoTo || '');
        let len = Math.max(dayms, hi - lo + dayms) || 30 * dayms;
        let start = move === 'today' ? t : Number.isFinite(lo) ? lo + dir * len : t;
        w.chronoFrom = dayISO(start);
        w.chronoTo = dayISO(start + len - dayms);
        w.chronoAnchor = w.chronoFrom;
        return;
    } if (scale === 'day' || scale === 'week') {
        let n = scale === 'day' ? 1 : 7;
        if (scale === 'week')
            a = new Date(t - ((a.getUTCDay() - (preferences.weekStart === '0' ? 0 : 1) + 7) % 7) * dayms);
        a = new Date(a.getTime() + dir * n * dayms);
        b = new Date(a.getTime() + (n - 1) * dayms);
    }
    else {
        let n = scale === 'year' ? 12 : scale === 'quarter' ? 3 : 1, m = Math.floor(a.getUTCMonth() / n) * n;
        a = new Date(Date.UTC(a.getUTCFullYear(), m + dir * n, 1));
        b = new Date(Date.UTC(a.getUTCFullYear(), a.getUTCMonth() + n, 0));
    } w.chronoFrom = dayISO(a); w.chronoTo = dayISO(b); w.chronoAnchor = w.chronoFrom; }
    document.addEventListener('change', e => { let k = e.target.dataset.graphField; if (!k)
        return; let [id, f] = k.split(':'), w = wins().find(x => x.id === id); if (!w)
        return; w[f] = e.target.type === 'checkbox' ? (e.target.checked ? 'yes' : 'no') : e.target.value; if (f !== 'graphPage')
        w.graphPage = '1'; w.graphLinkPage = '1'; render(); });
    function svgPoint(svg, x, y) { return new DOMPoint(x, y).matrixTransform(svg.getScreenCTM().inverse()); }
    document.addEventListener('wheel', e => { let g = e.target.closest('[data-graph]'), ch = e.target.closest('[data-chrono-window]'); if (!g && !ch)
        return; if (modal)
        return; e.preventDefault(); if (g) {
        let w = getActual(g.dataset.graph);
        if (!w)
            return;
        let svg = g.querySelector('svg'), p = svgPoint(svg, e.clientX, e.clientY), z = w.zoom || 1, n = Math.max(.35, Math.min(6, z * Math.exp(-e.deltaY * .0015)));
        w.panX = p.x - 300 - (p.x - 300 - (w.panX || 0)) * n / z;
        w.panY = p.y - 190 - (p.y - 190 - (w.panY || 0)) * n / z;
        w.zoom = n;
        g.querySelector('[data-graph-transform]').setAttribute('transform', `translate(${w.panX} ${w.panY}) translate(300 190) scale(${w.zoom}) translate(-300 -190)`);
        queuePrefs();
        return;
    } let w = getActual(ch.dataset.chronoWindow); if (!w)
        return; let lo = Number(ch.dataset.chronoMin), hi = Number(ch.dataset.chronoMax), rail = ch.querySelector('.chronoscale'), r = rail.getBoundingClientRect(), f = Math.max(0, Math.min(1, ((e.clientX - r.left) / r.width - .04) / .92)), days = Math.max(1, Math.min(36525, Math.round((hi - lo) / dayms * Math.exp(e.deltaY * .0015)))), n = days * dayms, anchor = lo + (hi - lo) * f, start = Math.round((anchor - n * f) / dayms) * dayms; rememberScroll(); chronoRange(w, start, start + n - dayms); render(); }, { passive: false });
    let nodeDrag = null, suppressNodeClick = 0;
    document.addEventListener('pointerdown', e => { let el = e.target.closest('[data-node]'); if (!el || e.button !== 0 || modal)
        return; let g = el.closest('[data-graph]'), w = getActual(g.dataset.graph), m = el.transform.baseVal.consolidate().matrix; if (!w)
        return; nodeDrag = { el, g, w, id: el.dataset.node, x: e.clientX, y: e.clientY, a: m.e, b: m.f, moved: false }; e.stopImmediatePropagation(); }, true);
    document.addEventListener('pointermove', e => { if (!nodeDrag)
        return; let d = nodeDrag; if (Math.hypot(e.clientX - d.x, e.clientY - d.y) < 4 && !d.moved)
        return; d.moved = true; let g = d.g.querySelector('[data-graph-transform]'), mat = g.getScreenCTM().inverse(), p = new DOMPoint(e.clientX, e.clientY).matrixTransform(mat), q = new DOMPoint(d.x, d.y).matrixTransform(mat); d.pos = [Math.max(-10000, Math.min(10000, d.a + p.x - q.x)), Math.max(-10000, Math.min(10000, d.b + p.y - q.y))]; d.el.setAttribute('transform', `translate(${d.pos[0]} ${d.pos[1]})`); e.preventDefault(); }, true);
    function endNodeDrag() { let d = nodeDrag; nodeDrag = null; if (!d?.moved)
        return; if (!Object.hasOwn(d.w.graphNodes || {}, d.id) && Object.keys(d.w.graphNodes || {}).length >= 512) {
        toast(tr('Limite de positions personnalisées atteinte.'));
        render();
        return;
    } d.w.graphNodes = { ...(d.w.graphNodes || {}), [d.id]: d.pos }; suppressNodeClick = Date.now() + 250; rememberScroll(); render(); }
    document.addEventListener('pointerup', endNodeDrag, true);
    document.addEventListener('pointercancel', endNodeDrag, true);
    document.addEventListener('click', e => { if (Date.now() < suppressNodeClick && e.target.closest('[data-node]')) {
        e.stopImmediatePropagation();
        e.preventDefault();
    } }, true);
    document.addEventListener('dblclick', e => { let el = e.target.closest('[data-node]'); if (!el)
        return; let w = getActual(el.closest('[data-graph]').dataset.graph); if (!w)
        return; let m = el.transform.baseVal.consolidate().matrix; w.panX = (300 - m.e) * (w.zoom || 1); w.panY = (190 - m.f) * (w.zoom || 1); w.selected = el.dataset.node; render(); });
    document.addEventListener('click', e => { let el = e.target.closest('[data-a]'); if (el) {
        if (el.tagName === 'A')
            e.preventDefault();
        action(el.dataset.a, el);
        return;
    } if (e.target.matches('[data-modal-back]')) {
        closeModal();
        return;
    } if (context && !e.target.closest('.context-menu')) {
        context = null;
        render();
        return;
    } if (orbit && !e.target.closest('.orbital') && !e.target.closest('.orbit-anchor')) {
        orbit = null;
        render();
        return;
    } let we = e.target.closest('.window[data-win]'); if (we && !e.target.closest('input,select,textarea,button,[role=button],.graphbox,.winbar')) {
        let w = findWin(we.dataset.win);
        if (w && w.id !== space().front) {
            rememberScroll();
            selectFront(w);
            render();
        }
    } });
    document.addEventListener('change', e => { let el = e.target; if (el.id === 'design') {
        modeChange(+el.value);
        return;
    } let a = el.dataset.change; if (!a)
        return; rememberScroll(); let [k, id] = a.split(':'); if (k === 'status') {
        updateStatus(id, el.value);
    }
    else {
        let w = getActual(id);
        if (w) {
            w[k] = el.value;
            if (k === 'statTrendKind')
                w.statTrendPage = '1';
            if (['view', 'dirSort', 'dirSize'].includes(k) && workspaceDirectoryKinds.includes(w.kind)) {
                preferences.moduleDefaults = { ...(preferences.moduleDefaults || {}), [w.kind]: { ...(preferences.moduleDefaults?.[w.kind] || {}), [k]: el.value } };
                for (let other of wins())
                    if (other.kind === w.kind && other !== w)
                        other[k] = el.value;
            }
            if (k.startsWith('dir') && k !== 'dirPage')
                w.dirPage = '1';
            w.scroll = 0;
            render();
        }
    } });
    document.addEventListener('input', e => { let el = e.target; if (el.id === 'global-search') {
        modal.q = el.value;
        $('#search-results').innerHTML = resultsHTML(el.value);
        return;
    } if (el.dataset.filter) {
        let w = getActual(el.dataset.filter);
        if (w) {
            w.filter = el.value;
            w.dirPage = '1';
            let tmp = document.createElement('div');
            tmp.innerHTML = listContents(w);
            let list = el.closest('.winbody').querySelector('.listrows');
            list.innerHTML = tmp.querySelector('.listrows').innerHTML;
        }
    } });
    document.addEventListener('submit', e => { e.preventDefault(); if (e.target.id === 'edit-form')
        saveForm(e.target); if (e.target.id === 'space-form') {
        let name = new FormData(e.target).get('name').trim();
        if (!name)
            return;
        let s = makeSpace(name, []);
        st().spaces.push(s);
        st().space = s.id;
        st().showDesktop = false;
        modal = null;
        render();
        toast(tr('Nouvel espace créé'));
    } });
    document.addEventListener('keydown', e => { if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        showModal({ kind: 'search', q: '' });
    } if (e.key === 'Escape') {
        if (modal) {
            closeModal();
        }
        else if (overview || orbit || context) {
            overview = false;
            orbit = null;
            context = null;
            render();
        }
    } if ((e.key === 'Enter' || e.key === ' ') && e.target.matches('g[role=button][data-a]')) {
        e.preventDefault();
        action(e.target.dataset.a, e.target);
    } });
    document.addEventListener('dblclick', e => { let bar = e.target.closest('[data-drag]'); if (bar && !e.target.closest('button')) {
        if (mode === 8) {
            action('focus:' + bar.dataset.drag, bar);
        }
        else if (innerWidth > 700) {
            rememberScroll();
            toggleMax(bar.dataset.drag);
        }
    } });
    document.addEventListener('contextmenu', e => { if (!e.target.closest('#workspace') || e.target.closest('.modal,.graphbox,input,textarea'))
        return; e.preventDefault(); rememberScroll(); let r = $('#workspace').getBoundingClientRect(), x = e.clientX - r.left, y = e.clientY - r.top, win = e.target.closest('.window')?.dataset.win; activateOrbit(x, y, win || null); });
    let drag = null;
    document.addEventListener('pointerdown', e => { if (e.button !== 0 || modal)
        return; let bar = e.target.closest('[data-drag]'), rs = e.target.closest('[data-resize]'), graph = e.target.closest('[data-graph]'); if (graph && !e.target.closest('[data-a]')) {
        let w = getActual(graph.dataset.graph);
        if (!w)
            return;
        drag = { kind: 'graph', w, graph, x: e.clientX, y: e.clientY, px: w.panX || 0, py: w.panY || 0 };
        e.preventDefault();
        return;
    } if ((bar || rs) && !e.target.closest('button')) {
        let id = (bar || rs).dataset[bar ? 'drag' : 'resize'], w = findWin(id);
        if (!w)
            return;
        rememberScroll();
        if (innerWidth <= 700) {
            selectFront(w);
            return;
        }
        let layer = $('#layer');
        if (!layer)
            return;
        let r = layer.getBoundingClientRect(), el = (bar || rs).closest('.window');
        if (mode === 8) {
            selectFront(w);
            render();
            return;
        }
        if (w.max) {
            return;
        }
        selectFront(w);
        document.querySelectorAll('.window[data-win]').forEach(x => { x.classList.toggle('front', x === el); x.classList.toggle('mobile-front', x === el); if (mode === 3 && st().focus)
            x.classList.toggle('dimmed', x !== el); });
        el.style.zIndex = Math.min(w.z, 1400);
        drag = { kind: mode === 4 ? 'swap' : rs ? 'resize' : 'move', w, el, r, x: e.clientX, y: e.clientY, orig: [w.x, w.y, w.w, w.h], moved: false, swap: null };
        e.preventDefault();
        return;
    } let el = e.target.closest('.window[data-win]'); if (el) {
        let w = findWin(el.dataset.win);
        if (w && w.id !== space().front && mode !== 8) {
            selectFront(w);
            document.querySelectorAll('.window[data-win]').forEach(x => { x.classList.toggle('front', x === el); x.classList.toggle('mobile-front', x === el); if (mode === 3 && st().focus)
                x.classList.toggle('dimmed', x !== el); });
            el.style.zIndex = Math.min(w.z, 1400);
        }
    } });
    document.addEventListener('pointermove', e => { if (!drag)
        return; if (drag.kind === 'graph') {
        let d = drag, rect = d.graph.getBoundingClientRect();
        d.w.panX = d.px + (e.clientX - d.x) * 600 / rect.width;
        d.w.panY = d.py + (e.clientY - d.y) * 380 / rect.height;
        d.graph.querySelector('[data-graph-transform]').setAttribute('transform', `translate(${d.w.panX} ${d.w.panY}) translate(300 190) scale(${d.w.zoom}) translate(-300 -190)`);
        return;
    } let d = drag, dx = (e.clientX - d.x) * 100 / d.r.width, dy = (e.clientY - d.y) * 100 / d.r.height; if (Math.abs(e.clientX - d.x) + Math.abs(e.clientY - d.y) > 4)
        d.moved = true; if (d.kind === 'swap') {
        document.querySelectorAll('.swap-target').forEach(el => el.classList.remove('swap-target'));
        let target = document.elementFromPoint(e.clientX, e.clientY)?.closest('.window[data-win]');
        d.swap = target && target.dataset.win !== d.w.id ? target.dataset.win : null;
        if (d.swap)
            target.classList.add('swap-target');
        return;
    } if (d.kind === 'move') {
        d.w.x = Math.max(0, Math.min(100 - d.w.w, d.orig[0] + dx));
        d.w.y = Math.max(0, Math.min(100 - d.w.h, d.orig[1] + dy));
        d.el.style.left = d.w.x + '%';
        d.el.style.top = d.w.y + '%';
    }
    else if (d.kind === 'resize') {
        let minW = Math.min(100, Math.max(15, 290 / d.r.width * 100)), minH = Math.min(100, Math.max(15, 190 / d.r.height * 100));
        d.w.w = Math.max(Math.min(minW, 100 - d.w.x), Math.min(100 - d.w.x, e.clientX >= d.r.right - 1 ? 100 - d.w.x : d.orig[2] + dx));
        d.w.h = Math.max(Math.min(minH, 100 - d.w.y), Math.min(100 - d.w.y, e.clientY >= d.r.bottom - 1 ? 100 - d.w.y : d.orig[3] + dy));
        d.el.style.width = d.w.w + '%';
        d.el.style.height = d.w.h + '%';
    } });
    function finishDrag() { if (!drag)
        return; let d = drag; drag = null; if (d.kind === 'graph') {
        queuePrefs();
        return;
    } if (!d.moved) {
        syncHeaderWindows();
        return;
    } if (d.kind === 'swap' && d.moved && d.swap) {
        let a = wins().indexOf(d.w), b = wins().findIndex(w => w.id === d.swap);
        if (a >= 0 && b >= 0) {
            [wins()[a], wins()[b]] = [wins()[b], wins()[a]];
            toast(tr('Zones échangées'));
        }
    } rememberScroll(); render(); }
    document.addEventListener('pointerup', finishDrag);
    document.addEventListener('pointercancel', finishDrag);
    window.addEventListener('resize', () => { if (orbit || context) {
        orbit = null;
        context = null;
        render();
    } });
    // dev.8: named, independent views. The ID is a desktop target, while the
    // original entity remains the scope for all business queries and exports.
    const namedFields = { timeline: ['chrono', 'filter', 'type', 'scope', 'chronoFrom', 'chronoTo', 'chronoOrigin', 'chronoScale', 'chronoAnchor', 'chronoTag', 'chronoCompanies', 'chronoContacts', 'chronoOffers', 'chronoApps', 'chronoArchived', 'chronoMini', 'chronoIdle'], relations: ['graphLayer', 'graphDepth', 'graphLayout', 'graphQuery', 'graphTags', 'graphSector', 'graphArchived', 'graphCollapse', 'graphExpanded', 'graphPage', 'graphLinkPage', 'selected', 'panX', 'panY', 'zoom', 'graphNodes'] };
    function namedViews() { return Array.isArray(preferences.savedViews) ? preferences.savedViews.filter(x => x && namedFields[x.kind] && typeof x.id === 'string' && typeof x.name === 'string' && x.options) : []; }
    function namedView(w) { return namedViews().find(x => x.id === w.target && x.kind === w.kind); }
    function viewTarget(w) { return namedView(w)?.target ?? w.target ?? ''; }
    function namedViewTools(w) { let saved = namedView(w), list = namedViews().filter(x => x.kind === w.kind); return `<details class="named-views"><summary>Vues enregistrées (${list.length})${saved ? ' · ' + esc(saved.name) : ''}</summary><div class="row wrap">${btn(tr('Enregistrer une nouvelle vue'), 'named-save:' + w.id, 'star')}${saved ? btn(tr('Actualiser cette vue'), 'named-update:' + w.id, 'check') : ''}</div>${list.map(v => `<div class="row wrap named-view-row"><button class="lab-btn" data-a="${openAction(v.kind, v.id)}">${esc(v.name)}</button>${ib('star', isPinned(v.kind, v.id) ? 'Retirer du bureau' : tr('Épingler au bureau'), 'pin:' + v.kind + ':' + v.id, isPinned(v.kind, v.id) ? 'active' : '')}${ib('close', tr('Supprimer la vue'), 'named-delete:' + v.id)}</div>`).join('')}</details>`; }
    function viewUUID() { let a = crypto.getRandomValues(new Uint8Array(16)); a[6] = (a[6] & 15) | 64; a[8] = (a[8] & 63) | 128; let h = Array.from(a, x => x.toString(16).padStart(2, '0')).join(''); return 'view-' + h.replace(/^(........)(....)(....)(....)(............)$/, '$1-$2-$3-$4-$5'); }
    function viewOptions(w) { let o = {}; for (const k of namedFields[w.kind])
        if (w[k] !== undefined)
            o[k] = structuredClone(w[k]); return o; }
    async function changeNamedViews(change) { if (prefBusy)
        throw Error('Une sauvegarde du profil est en cours, réessayer.'); await savePreferences(); let current = await api('preferences'); let list = Array.isArray(current.savedViews) ? current.savedViews : []; let next = change(list); let result = await api('preferences', 'PATCH', { ...current, savedViews: next, rev: current.rev }); adoptPreferences(result); return result; }
    async function namedViewAction(a, b, c, d) {
        if (!a.startsWith('named-') && a !== 'chrono-mini-range')
            return false;
        try {
            if (a === 'chrono-mini-range') {
                let w = getActual(b);
                if (w) {
                    rememberScroll();
                    chronoRange(w, Date.parse(c), Date.parse(d));
                    render();
                }
                return true;
            }
            if (a === 'named-save') {
                let w = getActual(b);
                if (!w)
                    return true;
                let dlg = labDialog(tr('Enregistrer la vue'), '<form><label>Nom<input required name="name" maxlength="80"></label><p class="hint">Critères, cadrage et disposition sont mémorisés dans le profil serveur ; les résultats restent dynamiques.</p><button class="lab-btn primary" type="submit">Enregistrer</button></form>');
                labForm(dlg, async (fd) => { let name = String(fd.get('name') || '').trim(); if (!name)
                    throw Error('Nom obligatoire'); let item = { id: viewUUID(), kind: w.kind, target: viewTarget(w), name, options: viewOptions(w) }; await changeNamedViews(list => { if (list.length >= 40)
                    throw Error('Limite de 40 vues'); return [...list, item]; }); dlg.close(); openWin(w.kind, item.id); toast(tr('Vue enregistrée')); });
                return true;
            }
            if (a === 'named-update') {
                let w = getActual(b), v = w && namedView(w);
                if (v && confirm(tr('Remplacer les réglages enregistrés de cette vue ?'))) {
                    await changeNamedViews(list => list.map(x => x.id === v.id ? { ...x, options: viewOptions(w) } : x));
                    render();
                    toast(tr('Vue actualisée'));
                }
                return true;
            }
            if (a === 'named-delete') {
                if (confirm(tr('Supprimer cette vue sans modifier les données ?'))) {
                    await changeNamedViews(list => list.filter(x => x.id !== b));
                    st().pins = st().pins.filter(x => x.id !== b);
                    space().windows = space().windows.filter(x => x.target !== b);
                    fixFront();
                    render();
                }
                return true;
            }
        }
        catch (e) {
            onError(e);
            return true;
        }
        return false;
    }
    function chronoMiniPanel(w, events) { let dates = events.map(e => Date.parse(e.date + 'T00:00:00Z')).filter(Number.isFinite), toggle = `<label class="hint">${tr('Mini-navigation')} <select data-chrono-field="${w.id}:chronoMini"><option value="yes">${tr('Afficher')}</option><option value="no" ${w.chronoMini === 'no' ? 'selected' : ''}>${tr('Masquer')}</option></select></label>`; if (w.chronoMini === 'no' || !dates.length)
        return toggle; let lo = dates.reduce((a, b) => Math.min(a, b), Infinity), hi = dates.reduce((a, b) => Math.max(a, b), -Infinity), days = Math.round((hi - lo) / dayms) + 1, width = Math.max(1, Math.ceil(days / 12)), n = Math.ceil(days / width), bins = Array(n).fill(0); for (let t of dates)
        bins[Math.min(n - 1, Math.floor((t - lo) / (width * dayms)))]++; let max = Math.max(1, ...bins), from = w.chronoFrom || dayISO(lo), to = w.chronoTo || dayISO(hi); return toggle + `<div class="chrono-mini" data-chrono-mini="${w.id}" aria-label="${tr('Navigation sur la période complète')}">${bins.map((v, i) => { let a = dayISO(lo + i * width * dayms), b = dayISO(Math.min(hi, lo + ((i + 1) * width - 1) * dayms)); return `<button title="${a} — ${b} : ${v} ${tr('événements')}" data-a="chrono-mini-range:${w.id}:${a}:${b}" data-mini-from="${a}" data-mini-to="${b}" aria-pressed="${a <= to && b >= from}" style="--mini-height:${Math.max(8, 100 * v / max)}%"><span></span><small>${v}</small></button>`; }).join('')}</div><p class="hint">${dayISO(lo)} — ${dayISO(hi)} · ${tr('Période affichée')} : ${esc(from)} — ${esc(to)} · ${tr('Cliquer ou glisser pour cadrer une période.')}</p>`; }
    function coordinateLabelMap(labels = []) { let m = new Map(); for (let x of labels || []) {
        if (typeof x !== 'string')
            continue;
        let i = x.indexOf('\t');
        if (i > 0 && !m.has(x.slice(0, i)))
            m.set(x.slice(0, i), x.slice(i + 1));
    } return m; }
    function coordinateLine(key, value, label) { return `<div class="repeatline coordinate-line"><input name="${key}" value="${esc(value)}" aria-label="${key === 'phones' ? 'Téléphone' : 'E-mail'}"><input data-coordinate-label placeholder="Libellé facultatif" aria-label="Libellé facultatif" maxlength="80" value="${esc(label)}">${ib('close', tr('Supprimer la ligne'), 'remove-repeat')}</div>`; }
    function coordinateRepeat(key, title, values = [], labels = []) { let map = coordinateLabelMap(labels); return `<div class="repeat" data-repeat="${key}" data-coordinate><div class="row"><span class="grow muted">${title}</span>${ib('plus', tr('Ajouter une coordonnée'), 'add-repeat:' + key)}</div>${(values?.length ? values : ['']).map(v => coordinateLine(key, v, map.get(v) || '')).join('')}</div>`; }
    function coordinateFields(form) { let out = {}; for (let key of ['phones', 'emails']) {
        let wrap = form.querySelector('[data-repeat="' + key + '"][data-coordinate]');
        if (!wrap)
            continue;
        let values = [], labels = [], seen = new Set();
        for (let row of wrap.querySelectorAll('.coordinate-line')) {
            let v = row.querySelector('input[name="' + key + '"]').value.trim(), l = row.querySelector('[data-coordinate-label]').value.trim();
            if (!v || seen.has(v))
                continue;
            seen.add(v);
            values.push(v);
            if (l)
                labels.push(v + '\t' + l);
        }
        out[key] = values;
        out[key === 'phones' ? 'phoneLabels' : 'emailLabels'] = labels;
    } return out; }
    function chronoIdlePanel(w, events) { let enabled = w.chronoIdle === 'yes', threshold = Number(preferences.chronoIdleDays || 30); let toggle = `<label class="hint">${tr("Intervalles historiques d’inactivité")} <select data-chrono-field="${w.id}:chronoIdle"><option value="no">${tr("Masquer")}</option><option value="yes" ${enabled ? 'selected' : ''}>${tr("Afficher")}</option></select></label>`; if (!enabled)
        return toggle; let groups = new Map(), target = viewTarget(w); for (let e of events) {
        if (e.automatic === 'true' || e.state === 'trash' || e.state === 'archived' && w.chronoArchived !== 'yes' || w.scope && e.company !== w.scope)
            continue;
        let key = target || e.company;
        if (!key)
            continue;
        let t = Date.parse(e.date + 'T00:00:00Z');
        if (!Number.isFinite(t))
            continue;
        if (!groups.has(key))
            groups.set(key, new Set());
        groups.get(key).add(t);
    } let gaps = []; for (let [id, vals] of groups) {
        let a = [...vals].sort((a, b) => a - b);
        for (let i = 1; i < a.length; i++) {
            let days = Math.round((a[i] - a[i - 1]) / dayms);
            if (days >= threshold && (!w.chronoFrom || dayISO(a[i]) >= w.chronoFrom) && (!w.chronoTo || dayISO(a[i - 1]) <= w.chronoTo))
                gaps.push({ id, from: dayISO(a[i - 1]), to: dayISO(a[i]), days });
        }
    } gaps.sort((a, b) => b.to.localeCompare(a.to) || b.days - a.days); return toggle + `<details class="named-views"><summary>${gaps.length} intervalles ≥ ${threshold} jours</summary><p class="hint">Durées écoulées entre deux interactions réelles enregistrées. Les événements automatiques sont exclus ; aucune suggestion de relance. Les dates sans interaction connue ne prouvent pas l’inactivité réelle.</p>${gaps.slice(0, 100).map(g => `<p>${esc(co(g.id)?.name || pe(g.id) && person(pe(g.id)) || get('offers', g.id)?.title || get('apps', g.id)?.title || 'Contexte')} · ${g.from} → ${g.to} · <b>${g.days} jours</b></p>`).join('') || empty(tr('Aucun intervalle connu'))}${gaps.length > 100 ? '<p class="hint">100 intervalles les plus récents affichés.</p>' : ''}</details>`; }
    function documentAssociations(w) { const id = w.target, k = collection[w.kind], types = { companies: 'company', contacts: 'person', offers: 'offer', apps: 'app', events: 'event', tasks: 'task', campaigns: 'campaign' }; if (w.kind === 'doc') {
        const d = get('docs', id);
        if (!d)
            return '';
        let pairs = [];
        for (const [field, type] of Object.entries(types)) {
            let single = ({ companies: 'company', offers: 'offer', apps: 'app', events: 'event', tasks: 'task' })[field];
            for (const v of new Set([...(d[field] || []), single && d[single]].filter(Boolean)))
                pairs.push([field, type, v]);
        }
        return '<h3>Fiches associées</h3><div class="row wrap">' + (pairs.map(([field, type, v]) => btn(labelRecord(field, v), 'open:' + type + ':' + v, kinds[type])).join('') || empty(tr('Aucune association'))) + '</div>';
    } if (!types[k])
        return ''; let rows = db.docs.filter(d => d.state !== 'trash' && (d[k]?.includes(id) || d[({ companies: 'company', offers: 'offer', apps: 'app', events: 'event', tasks: 'task' })[k]] === id)); return rows.length ? '<h3>Documents liés</h3>' + rows.map(docRow).join('') : ''; }
    function recordConsultation(kind, id) { if (!loaded || preferences.historyRecords !== true || !collection[kind] || !id)
        return; api('activity-history', 'POST', { history: 'records', kind: collection[kind], id }).catch(() => { }); }
    function recordSearch(q) { q = String(q || '').trim(); if (!loaded || preferences.historySearch !== true || !q || q.startsWith('>') || q.length > 500)
        return; api('activity-history', 'POST', { history: 'search', query: q }).catch(() => { }); }
    async function activityPanel() { let h = await api('activity-history'); let d = labDialog(tr('Historiques privés'), `<p class="hint">${tr("Facultatifs et distincts. Aucune saisie au clavier ni navigation en arrière-plan n’est enregistrée.")}</p><form><label><input name="historySearch" type="checkbox" ${h.historySearch ? 'checked' : ''}> ${tr("Mémoriser les recherches utilisées")}</label><label><input name="historyRecords" type="checkbox" ${h.historyRecords ? 'checked' : ''}> ${tr("Mémoriser les fiches consultées")}</label><button class="lab-btn primary" type="submit">${tr("Enregistrer")}</button></form><h3>${tr("Recherches récentes")}</h3>${h.search.map(x => `<div class="row"><button type="button" class="lab-btn" data-history-query="${esc(x.query)}">${esc(x.query)}</button><small>${esc(x.at.slice(0, 10))}</small></div>`).join('') || empty(tr('Aucune recherche enregistrée'))}<button class="lab-btn" data-history-clear="search">${tr("Effacer les recherches")}</button><h3>${tr("Consultations récentes")}</h3>${h.records.map(x => { let o = get(x.kind, x.id); return o && o.state !== 'trash' ? `<div class="row"><button class="lab-btn" data-history-record="${esc(x.kind + ':' + x.id)}">${esc(o.name || o.title || person(o))}</button><small>${esc(x.at.slice(0, 10))}</small></div>` : ''; }).join('') || empty(tr('Aucune fiche enregistrée'))}<button class="lab-btn" data-history-clear="records">${tr("Effacer les consultations")}</button>`); labForm(d, async (fd) => { await saveProfilePatch({ historySearch: fd.has('historySearch'), historyRecords: fd.has('historyRecords') }); await activityPanel(); }); d.querySelectorAll('[data-history-clear]').forEach(x => x.onclick = async () => { if (confirm(tr('Effacer cet historique uniquement ?'))) {
        await api('activity-history', 'DELETE', { history: x.dataset.historyClear });
        await activityPanel();
    } }); d.querySelectorAll('[data-history-query]').forEach(x => x.onclick = () => { d.close(); showModal({ kind: 'search', q: x.dataset.historyQuery }); serverSearch(x.dataset.historyQuery); }); d.querySelectorAll('[data-history-record]').forEach(x => x.onclick = () => { d.close(); let [k, id] = x.dataset.historyRecord.split(':'); openWin(singular[k], id); }); }
    // Dev.10: campaign context, atomic file import, and owner workspace settings.
    Object.assign(enLabels, { 'Campagne active': 'Active campaign', 'Sans campagne': 'No campaign', 'Import multiple': 'Import multiple files', 'Déposer des fichiers ici': 'Drop files here', 'Arborescence': 'Category tree', 'Fichier requis': 'File required', 'Tableau de bord': 'Dashboard', 'Configurer les widgets': 'Configure widgets', 'Ajouter un widget': 'Add a widget', 'Retirer': 'Remove', 'Agrandir': 'Enlarge', 'Réduire la largeur': 'Reduce width', 'Hauteur': 'Height', 'Système': 'System', 'Apparence': 'Appearance', 'Préférences': 'Preferences', 'Personnalisation': 'Customization', 'Données': 'Data', 'Maintenance': 'Maintenance', 'Réinitialiser': 'Reset', 'Limite documentaire': 'Document size limit', 'Occupation du stockage': 'Storage usage', 'Import documentaire': 'Document import', 'Importer': 'Import', 'Catégorie': 'Category', 'Contexte': 'Context', 'Conserver les fiches et les fichiers': 'Keep records and files', 'Dossier de documents': 'Document library', 'Premier jour de la semaine': 'First day of week', 'Devise par défaut': 'Default currency', 'Format des dates': 'Date format', 'Format local': 'Local format', 'Taille du texte': 'Text size', 'Densité': 'Density', 'Normal': 'Normal', 'Compact': 'Compact', 'Confortable': 'Comfortable', 'Fond': 'Background', 'Couleur unie': 'Solid color', 'Dégradé': 'Gradient', 'Accent': 'Accent', 'Automatique': 'Automatic', 'Clair': 'Light', 'Sombre': 'Dark', 'Durée des animations': 'Animation duration', 'Réinitialisations sélectives': 'Selective resets', 'Tous les paramètres': 'All preferences', 'Fichiers importés': 'Imported files', 'Documents liés': 'Linked documents', 'Ouvrir la campagne': 'Open campaign', 'Aucune campagne active': 'No active campaign', 'Utiliser ce contexte': 'Use this context', 'Quitter le contexte': 'Clear context', 'Historique de la campagne': 'Campaign history', 'Réseau de la campagne': 'Campaign network', 'Actions de la campagne': 'Campaign tasks', 'Candidatures de la campagne': 'Campaign applications', 'Recrutement': 'Recruitment', 'Interactions': 'Interactions', 'Afficher le stockage': 'Show storage', 'Mio par fichier': 'MiB per file', 'Aucun widget': 'No widgets', 'Déplacer à gauche': 'Move left', 'Déplacer à droite': 'Move right', 'Dossier sans catégorie': 'Uncategorized', 'Non calculable': 'Not calculable', 'Taille de page': 'Page size', 'Lundi': 'Monday', 'Dimanche': 'Sunday', 'Référentiels': 'Reference lists' });
    const workspaceDirectoryKinds = ['companies', 'contacts', 'offers', 'apps', 'events', 'docs', 'campaigns'];
    const profileLocale = () => preferences.language === 'en' ? 'en-GB' : 'fr-FR';
    function activeCampaign() { let c = get('campaigns', preferences.activeCampaign); return c && c.state === 'active' && !['Terminée', 'Abandonnée'].includes(c.status) ? c : null; }
    function campaignHeader() { const c = activeCampaign(); return `<button class="btn campaign-header" data-a="campaign-context" title="${esc(tr('Campagne active'))}${c ? ' : ' + esc(c.title) : ''}" aria-label="${esc(tr('Campagne active'))}">${ico('folder')}<span>${esc(c?.title || tr('Sans campagne'))}</span></button>`; }
    function campaignContext() { let c = activeCampaign(), choices = active(db.campaigns).filter(x => !['Terminée', 'Abandonnée'].includes(x.status)); let d = labDialog(tr('Campagne active'), `<form><label>${tr('Contexte')}<select name="campaign">${options(choices, c?.id || '', tr('Sans campagne'), x => x.id, x => x.title)}</select></label><p class="hint">${preferences.language === 'en' ? 'Prefills newly created records only. All modules remain accessible.' : 'Préremplit les nouvelles fiches, sans restreindre les modules généraux.'}</p><button class="lab-btn primary" type="submit">${tr('Enregistrer')}</button></form>${c ? `<button class="lab-btn" data-open-campaign>${tr('Ouvrir la campagne')}</button>` : ''}`); labForm(d, async (fd) => { await saveProfilePatch({ activeCampaign: String(fd.get('campaign') || '') }); d.close(); render(); }); d.querySelector('[data-open-campaign]')?.addEventListener('click', () => { d.close(); openWin('campaign', c.id); }); }
    function campaignMembers(id) {
        let result = Object.fromEntries(['companies', 'contacts', 'offers', 'apps', 'events', 'tasks', 'docs', 'campaigns'].map(k => [k, new Set()]));
        result.campaigns.add(id);
        const explicit = o => o.campaign === id || o.campaigns?.includes(id);
        const activeIDs = Object.fromEntries(Object.keys(result).map(k => [k, new Set(active(db[k]).map(o => o.id))]));
        const add = (k, x) => { if (x && activeIDs[k].has(x))
            result[k].add(x); };
        for (const k of ['companies', 'offers', 'apps', 'events', 'tasks', 'docs'])
            for (const o of active(db[k]))
                if (explicit(o)) {
                    result[k].add(o.id);
                    if (k !== 'companies')
                        add('companies', o.company);
                    for (const x of o.companies || [])
                        add('companies', x);
                    add('offers', o.offer);
                    add('apps', o.app);
                    add('contacts', o.contact);
                    for (const x of o.contacts || [])
                        add('contacts', x);
                }
        // Inherit only from an explicitly linked offer/application, never infer a
        // campaign for every interaction with a company in its network.
        for (const k of ['apps', 'events', 'tasks', 'docs'])
            for (const o of active(db[k]))
                if ((o.offer && result.offers.has(o.offer)) || (o.app && result.apps.has(o.app))) {
                    result[k].add(o.id);
                    add('companies', o.company);
                    add('contacts', o.contact);
                    for (const x of o.contacts || [])
                        add('contacts', x);
                }
        for (const p of active(db.contacts))
            if (p.companies?.some(x => result.companies.has(x)))
                result.contacts.add(p.id);
        return result;
    }
    function campaignRecords(k, id) { const members = campaignMembers(id)[k]; return db[k].filter(o => members.has(o.id)); }
    function campaignDashboard(c) {
        let members = campaignMembers(c.id);
        const labels = { companies: 'Entreprises', contacts: 'Contacts', offers: 'Annonces', apps: 'Candidatures', events: 'Échanges', tasks: 'Agenda', docs: 'Documents' };
        const n = members.apps.size, status = Object.fromEntries(statuses.map(x => [x, 0]));
        for (const a of db.apps)
            if (members.apps.has(a.id) && Object.hasOwn(status, a.status))
                status[a.status]++;
        return header(c.title, tr(c.status), btn(tr('Modifier'), 'form:campaign:' + c.id, 'edit')) + `<div class="row wrap">${btn(activeCampaign()?.id === c.id ? tr('Quitter le contexte') : tr('Utiliser ce contexte'), 'campaign-select:' + c.id, 'folder')}${btn('Chronos', 'open:timeline:' + c.id, 'time')}${btn('Constellation', 'open:relations:' + c.id, 'graph')}${btn('Agenda', 'open:agenda:' + c.id, 'calendar')}${btn(tr('Candidatures'), 'open:apps:' + c.id, 'folder')}${btn(tr('Documents'), 'open:docs:' + c.id, 'note')}</div><div class="rich-note">${richNote(c.notes)}</div><h3>${tr('Tableau de bord')}</h3><div class="app-grid">${Object.entries(labels).map(([k, l]) => `<div class="app-card"><small>${tr(l)}</small><strong>${members[k].size}</strong>${['apps', 'docs'].includes(k) ? btn(tr('Ouvrir'), 'open:' + k + ':' + c.id, 'arrow') : ''}</div>`).join('')}</div><h3>${tr('Candidatures')}</h3>${Object.entries(status).filter(([, v]) => v).map(([k, v]) => `<div class="stat-group"><div class="row"><span class="grow">${esc(tr(k))}</span><b>${v}</b></div><div class="stat-track"><div style="width:${100 * v / Math.max(1, n)}%"></div></div></div>`).join('')}${db.apps.filter(x => members.apps.has(x.id)).map(appRow).join('') || empty(tr('Aucune donnée'))}`;
    }
    async function importDocumentFile(metadata, file, id = '') { const f = new FormData(); f.append('metadata', JSON.stringify(metadata)); f.append('file', file, file.name); return api(id ? 'docs/' + encodeURIComponent(id) + '/replace-with-file' : 'documents/import', 'POST', f); }
    function documentTree(data, all, win, facet) { let groups = new Map(), visible = new Map(); for (let x of all) {
        let k = x.kind || '';
        groups.set(k, (groups.get(k) || 0) + 1);
    } for (let x of data) {
        let k = x.kind || '';
        if (!visible.has(k))
            visible.set(k, []);
        visible.get(k).push(x);
    } return [...groups].sort(([a], [b]) => a.localeCompare(b, profileLocale())).map(([k, n]) => { let rows = visible.get(k) || []; return `<details class="doc-category" ${rows.length ? 'open' : ''}><summary>${ico('folder')} ${esc(k || tr('Dossier sans catégorie'))} · ${n}</summary>${!facet && k ? `<button class="lab-btn" data-a="directory-category:${win}:${encodeURIComponent(k)}">${tr('Ouvrir cette catégorie')}</button>` : ''}${rows.map(x => rowFor('docs', x)).join('')}${rows.length < n ? `<small class="hint">${rows.length}/${n} · ${tr('Page courante')}</small>` : ''}</details>`; }).join(''); }
    function batchImport(campaign = '', files = []) {
        let chosen = [...files].slice(0, 20), done = new Set(), busy = false;
        let max = Number(preferences.documentLimitMiB || 32);
        let d = labDialog(tr('Import documentaire'), `<form><label>${tr('Fichiers')}<input type="file" name="files" multiple></label><div class="document-drop" data-batch-drop>${tr('Déposer des fichiers ici')}</div><p class="hint">20 ${tr('Fichiers')} · ${max} ${tr('Mio par fichier')} · ${preferences.language === 'en' ? 'Independent transactions; each result is reported.' : 'Transactions indépendantes ; résultat pour chaque fichier.'}</p><label>${tr('Catégorie')}<input name="kind" list="batch-categories" required><datalist id="batch-categories">${catalogNames('documentKinds', db.docs.map(x => x.kind)).map(x => `<option value="${esc(x)}">`).join('')}</datalist></label><label>${tr('Entreprise')}<select name="company">${options(active(db.companies), '', tr('Aucune'), x => x.id, x => x.name)}</select></label><label>${tr('Campagne')}<select name="campaign">${options(active(db.campaigns), campaign || activeCampaign()?.id || '', tr('Aucune'), x => x.id, x => x.title)}</select></label><div data-batch-files></div><button class="lab-btn primary" type="submit">${tr('Importer')}</button></form>`);
        let f = d.querySelector('form'), list = d.querySelector('[data-batch-files]'), submit = f.querySelector('[type=submit]');
        function draw() { list.innerHTML = chosen.map((x, i) => `<div class="batch-file"><label>${esc(x.name)} <small>${(x.size / (1 << 20)).toFixed(2)} Mio</small><input name="title_${i}" required value="${esc(x.name.replace(/\.[^.]+$/, '') || x.name)}" ${done.has(i) ? 'disabled' : ''}></label><span data-batch-status="${i}" role="status">${done.has(i) ? 'OK' : ''}</span></div>`).join('') || empty(tr('Aucune donnée')); submit.disabled = !chosen.length || chosen.every((_, i) => done.has(i)); }
        function select(files) { if (busy)
            return; if ([...files].length > 20) {
            d.querySelector('.lab-error').textContent = '20 fichiers maximum';
            return;
        } chosen = [...files]; done.clear(); draw(); }
        f.elements.files.onchange = () => select(f.elements.files.files);
        let drop = d.querySelector('[data-batch-drop]');
        drop.ondragover = e => { if (e.dataTransfer.types.includes('Files'))
            e.preventDefault(); };
        drop.ondrop = e => { e.preventDefault(); select(e.dataTransfer.files); };
        draw();
        f.onsubmit = async (e) => { e.preventDefault(); if (busy)
            return; busy = true; let fd = new FormData(f), metadata = { kind: String(fd.get('kind') || '').trim(), company: String(fd.get('company') || ''), campaigns: fd.get('campaign') ? [String(fd.get('campaign'))] : [] }; submit.disabled = true; f.elements.files.disabled = true; d.querySelector('.lab-error').textContent = ''; let errors = 0; for (let i = 0; i < chosen.length; i++) {
            if (done.has(i))
                continue;
            let row = list.querySelector(`[data-batch-status="${i}"]`);
            if (!d.isConnected)
                break;
            try {
                const file = chosen[i];
                if (!file.size || file.size > max * (1 << 20))
                    throw Error('Taille refusée');
                let name = String(fd.get('title_' + i) || '').trim();
                if (!name)
                    throw Error('Titre requis');
                await importDocumentFile({ ...metadata, name }, file);
                done.add(i);
                row.textContent = 'OK';
                list.querySelector(`[name="title_${i}"]`).disabled = true;
            }
            catch (e) {
                row.textContent = e.message;
                errors++;
            }
        } busy = false; f.elements.files.disabled = false; submit.disabled = chosen.every((_, i) => done.has(i)); d.querySelector('.lab-error').textContent = errors ? `${errors} échec(s) ; les fichiers importés ne seront pas recréés.` : ''; await refreshData(); if (done.size)
            toast(tr('Fichiers importés') + ' : ' + done.size); };
    }
    const dashboardLabels = { companies: 'Entreprises', contacts: 'Contacts', offers: 'Annonces', apps: 'Candidatures', events: 'Échanges', tasks: 'Agenda', docs: 'Documents', campaigns: 'Campagnes', recruitment: 'Recrutement', interactions: 'Interactions' };
    function dashboardLayout() { return Array.isArray(preferences.dashboard) ? preferences.dashboard : Object.keys(dashboardLabels).slice(0, 8).map(kind => ({ kind, width: 1, height: 1 })); }
    function dashboardGrid(s, drill) { let cards = dashboardLayout(); return `<div class="row wrap">${btn(tr('Configurer les widgets'), 'dashboard-config', 'menu')}</div><div class="dashboard-grid">${cards.map(x => { let o = s.counts[x.kind], content = o ? `<strong>${o.count}</strong>${drill(o.ids)}` : x.kind === 'recruitment' ? `<strong>${s.recruitment.sent}</strong><p>${esc(tr('Réponse humaine'))} : ${s.recruitment.reply.rate == null ? tr('Non calculable') : s.recruitment.reply.rate + ' %'}</p>${drill(s.recruitment.sentIds)}` : `<strong>${s.interactions.manual.count}</strong><p>${tr('Événements de gestion')} : ${s.interactions.automatic.count}</p>${drill(s.interactions.manual.ids)}`; return `<article class="app-card dashboard-widget" data-widget="${x.kind}" style="--widget-w:${x.width};--widget-h:${x.height}"><div class="row"><small class="grow">${esc(tr(dashboardLabels[x.kind]))}</small><button class="widget-handle" type="button" draggable="true" data-widget-drag="${x.kind}" title="${tr('Déplacer')}">${ico('move')}</button></div>${content}</article>`; }).join('') || empty(tr('Aucun widget'))}</div>`; }
    function dashboardConfigure() { let cards = structuredClone(dashboardLayout()), d = labDialog(tr('Configurer les widgets'), `<div data-widget-config></div><button class="lab-btn primary" data-save-widgets>${tr('Enregistrer')}</button>`), list = d.querySelector('[data-widget-config]'); function draw() { list.innerHTML = cards.map((x, i) => `<div class="widget-config-row"><b>${esc(tr(dashboardLabels[x.kind]))}</b><button type="button" class="lab-btn" data-widget-command="up:${i}" aria-label="${tr('Déplacer à gauche')}">↑</button><button type="button" class="lab-btn" data-widget-command="down:${i}" aria-label="${tr('Déplacer à droite')}">↓</button><label>${tr('Largeur')}<select data-widget-size="width:${i}"><option value="1" ${x.width === 1 ? 'selected' : ''}>1</option><option value="2" ${x.width === 2 ? 'selected' : ''}>2</option></select></label><label>${tr('Hauteur')}<select data-widget-size="height:${i}"><option value="1" ${x.height === 1 ? 'selected' : ''}>1</option><option value="2" ${x.height === 2 ? 'selected' : ''}>2</option></select></label><button class="lab-btn" data-widget-command="remove:${i}">${tr('Retirer')}</button></div>`).join('') + `<label>${tr('Ajouter un widget')}<select data-widget-add><option value="">${tr('Choisir')}</option>${Object.entries(dashboardLabels).filter(([k]) => !cards.some(x => x.kind === k)).map(([k, l]) => `<option value="${k}">${tr(l)}</option>`).join('')}</select></label>`; list.querySelectorAll('[data-widget-command]').forEach(x => x.onclick = () => { let [a, i0] = x.dataset.widgetCommand.split(':'), i = Number(i0); if (a === 'remove')
        cards.splice(i, 1);
    else {
        let j = i + (a === 'up' ? -1 : 1);
        if (j >= 0 && j < cards.length)
            [cards[i], cards[j]] = [cards[j], cards[i]];
    } draw(); }); list.querySelectorAll('[data-widget-size]').forEach(x => x.onchange = () => { let [k, i] = x.dataset.widgetSize.split(':'); cards[Number(i)][k] = Number(x.value); }); list.querySelector('[data-widget-add]').onchange = e => { if (e.target.value) {
        cards.push({ kind: e.target.value, width: 1, height: 1 });
        draw();
    } }; } draw(); d.querySelector('[data-save-widgets]').onclick = async () => { try {
        await saveProfilePatch({ dashboard: cards });
        d.close();
        render();
    }
    catch (e) {
        d.querySelector('.lab-error').textContent = e.message;
    } }; }
    const workspaceBranches = [['appearance', 'Apparence', 'sun'], ['desktop', 'Bureau', 'grid'], ['defaults', 'Préférences', 'menu'], ['notices', 'Notifications', 'mail'], ['custom', 'Personnalisation', 'star'], ['data', 'Données', 'folder'], ['security', 'Sécurité', 'check'], ['maintenance', 'Maintenance', 'reset']];
    let workspaceSettingsTab = 'system', sessionInfo = {};
    function wsSelect(key, label, values, def) { return `<label>${tr(label)}<select data-pref="${key}">${values.map(([k, l]) => `<option value="${esc(k)}" ${(preferences[key] ?? def) === k ? 'selected' : ''}>${esc(tr(l))}</option>`).join('')}</select></label>`; }
    function wsRange(key, label, min, max, def) { return `<label>${tr(label)} <input type="range" data-pref="${key}" min="${min}" max="${max}" value="${Number(preferences[key] ?? def)}"></label>`; }
    function workspaceSettings(w) {
        let b = workspaceSettingsTab, tools = (s) => `<div class="row wrap">${s}</div>`, color = (key, label, def) => `<label>${tr(label)}<input type="color" data-pref="${key}" value="${esc(preferences[key] || def)}"></label>`;
        let content = '';
        if (b === 'system')
            content = `<h3>${tr('Système')}</h3><p><b>Corpodex</b> · ${esc(sessionInfo.version || '0.1.0-dev.14')} · AGPL-3.0</p><p>${tr('Compte propriétaire')} : ${esc(sessionInfo.owner || '—')} · ${tr('Date de version')} : ${esc(sessionInfo.releaseDate || '—')}</p>${wsSelect('language', 'Langue / Language', [['fr', 'Français'], ['en', 'English']], 'fr')}<label>${tr('Fuseau horaire IANA (vide = serveur)')}<input data-pref="timezone" value="${esc(preferences.timezone || '')}" placeholder="Europe/Paris"></label>${wsSelect('dateFormat', 'Format des dates', [['locale', 'Format local'], ['iso', 'ISO 8601']], 'locale')}${wsSelect('weekStart', 'Premier jour de la semaine', [['1', 'Lundi'], ['0', 'Dimanche']], '1')}<label>${tr('Devise par défaut')}<input data-pref="defaultCurrency" maxlength="3" pattern="[A-Z]{3}" value="${esc(preferences.defaultCurrency || 'EUR')}"></label>${tools(btn(tr('Occupation du stockage'), 'storage-summary', 'folder') + btn(tr('Aide et commandes'), 'help', 'info'))}`;
        if (b === 'appearance')
            content = `<h3>${tr('Apparence')}</h3>${wsSelect('themeMode', 'Thème', [['dark', 'Sombre'], ['light', 'Clair'], ['auto', 'Automatique']], st().dark ? 'dark' : 'light')}${wsRange('opacity', 'Opacité', 40, 100, 78)}${wsRange('blur', 'Flou', 0, 20, 4)}${wsRange('textScale', 'Taille du texte', 85, 125, 100)}${wsSelect('density', 'Densité', [['normal', 'Normal'], ['compact', 'Compact'], ['comfortable', 'Confortable']], 'normal')}${color('accent', 'Accent', st().dark ? '#b9edda' : '#216d60')}${wsSelect('backgroundMode', 'Fond', [['default', 'V5'], ['solid', 'Couleur unie'], ['gradient', 'Dégradé'], ...(preferences.backgroundImage ? [['image', 'Image']] : [])], 'default')}${color('backgroundColor', 'Fond', '#10252d')}${color('backgroundColor2', 'Dégradé', '#678fa6')}<label>${tr('Image de fond locale')}<input type="file" accept="image/jpeg,image/png,image/webp" data-wallpaper></label><p class="hint">${tr('JPEG optimisé, synchronisé avec le profil serveur (96 Kio maximum).')}</p>${preferences.backgroundImage ? btn(tr('Retirer l’image'), 'wallpaper-clear', 'reset') : ''}<label><input type="checkbox" data-pref="animations" ${preferences.animations !== false ? 'checked' : ''}> ${tr('Animations')}</label>${wsRange('animationMs', 'Durée des animations', 100, 600, 300)}${btn(tr('Réinitialiser'), 'workspace-reset:appearance', 'reset')}`;
        if (b === 'desktop')
            content = `<h3>${tr('Bureau')}</h3>${tools(btn(tr('Bureau vide'), 'workspace-reset:desktop', 'reset') + btn(tr('Mosaïque'), 'arrange:tile', 'tile') + btn(tr('Configurer les widgets'), 'dashboard-config', 'grid'))}<p class="hint">${tr('Conserver les fiches et les fichiers')}</p>`;
        if (b === 'defaults')
            content = `<h3>${tr('Préférences')}</h3><label>${tr('Campagne active')} ${btn(tr('Contexte'), 'campaign-context', 'folder')}</label><label>${tr('Seuil historique d’inactivité')} <select data-pref="chronoIdleDays">${['30', '90', '180', '365'].map(v => `<option value="${v}" ${(preferences.chronoIdleDays || '30') === v ? 'selected' : ''}>${v}</option>`).join('')}</select></label>${workspaceDirectoryKinds.map(k => moduleDefaultControls(k)).join('')}${Object.keys(extendedDefaults).map(extendedDefaultControls).join('')}`;
        if (b === 'notices')
            content = `<h3>${tr('Notifications')}</h3>${btn(tr('Notifications'), 'notification-settings', 'mail')}`;
        if (b === 'custom')
            content = `<h3>${tr('Personnalisation')}</h3>${tools(btn(tr('Référentiels'), 'reference-panel', 'folder') + btn(tr('Configurer les widgets'), 'dashboard-config', 'grid'))}`;
        if (b === 'data')
            content = `<h3>${tr('Données')}</h3>${wsRange('documentLimitMiB', 'Limite documentaire', 1, 32, 32)}<p class="hint">${Number(preferences.documentLimitMiB || 32)} ${tr('Mio par fichier')}</p>${tools(btn(tr('Occupation du stockage'), 'storage-summary', 'folder') + btn(tr('Archives'), 'module:archives', 'folder') + btn(tr('Exporter le ZIP non chiffré'), 'export-plain', 'folder') + btn(tr('Exporter avec mot de passe'), 'export-encrypted', 'folder') + btn(tr('Restaurer une archive'), 'restore-archive', 'reset'))}`;
        if (b === 'security')
            content = `<h3>${tr('Sécurité')}</h3>${tools(btn(tr('Sécurité'), 'security-panel', 'menu') + btn(tr('Historiques privés'), 'activity-history', 'time') + btn(tr('Verrouiller'), 'lock-now', 'close') + btn(tr('Déconnexion'), 'logout', 'close'))}`;
        if (b === 'maintenance')
            content = `<h3>${tr('Maintenance')}</h3>${wsSelect('integrityFrequency', 'Diagnostic automatique', [['daily', 'Quotidien'], ['weekly', 'Hebdomadaire'], ['monthly', 'Mensuel']], 'weekly')}${wsSelect('journalRetentionDays', 'Conservation du journal', [['0', 'Illimitée'], ['30', '30 jours'], ['90', '90 jours'], ['365', '1 an'], ['730', '2 ans']], '0')}${tools(btn(tr('Diagnostic'), 'integrity', 'check') + btn(tr('Journal'), 'journal', 'note') + btn(tr('Doublons'), 'relation-duplicates', 'people') + btn(tr('Reconstruire l’index'), 'rebuild-index', 'reset'))}<h3>${tr('Réinitialisations sélectives')}</h3>${btn(tr('Tous les paramètres'), 'workspace-reset:all', 'reset')}<p class="hint">${tr('Conserver les fiches et les fichiers')}</p><pre class="pre" id="maintenance-result"></pre>`;
        return header(tr('Paramètres'), tr('Préférences serveur')) + `<div class="settings-orbital-layout"><nav class="settings-orbital" aria-label="${tr('Paramètres')}">${workspaceBranches.map(([k, l, i], n) => `<button class="settings-satellite ${b === k ? 'current' : ''}" data-a="workspace-tab:${k}" style="--node:${n}">${ico(i)}<span>${esc(tr(l))}</span></button>`).join('')}<button class="settings-core ${b === 'system' ? 'current' : ''}" data-a="workspace-tab:system">${ico('menu')}<span>${tr('Système')}</span></button></nav><section class="settings-pane">${content}</section></div>`;
    }
    function moduleDefaultControls(k) { let m = preferences.moduleDefaults?.[k] || {}, name = tr(modules.find(x => x[0] === k)?.[1] || k), select = (f, values, def) => `<select data-module-default="${k}:${f}" aria-label="${esc(name + ' ' + f)}">${values.map(([v, l]) => `<option value="${v}" ${(m[f] || def) === v ? 'selected' : ''}>${tr(l)}</option>`).join('')}</select>`; return `<div class="module-default"><b>${esc(name)}</b><div class="row wrap">${select('view', [['list', 'Liste'], ['cards', 'Cartes'], ['table', 'Tableau'], ...(k === 'apps' ? [['kanban', 'Kanban']] : []), ...(k === 'docs' ? [['tree', 'Arborescence']] : [])], 'list')}${select('dirSort', [['name', 'Alphabétique'], ['recent', 'Modification récente'], ['date', 'Date métier'], ...(['companies', 'contacts'].includes(k) ? [['interactions', 'Nombre d’échanges']] : [])], 'name')}${select('dirSize', [['25', '25'], ['50', '50'], ['100', '100']], '25')}${btn(tr('Réinitialiser'), 'workspace-reset:' + k, 'reset')}</div></div>`; }
    function applyWorkspaceStyle(sh) { let p = preferences; sh.style.fontSize = (14 * (Number(p.textScale) || 100) / 100) + 'px'; sh.dataset.density = ['compact', 'normal', 'comfortable'].includes(p.density) ? p.density : 'normal'; sh.style.setProperty('--user-animation-ms', (p.animationMs || 300) + 'ms'); let hex = v => typeof v === 'string' && /^#[a-f0-9]{6}$/i.test(v); if (hex(p.accent)) {
        sh.style.setProperty('--accent', p.accent);
        let rgb = p.accent.slice(1).match(/../g).map(x => parseInt(x, 16) / 255).map(x => x <= .04045 ? x / 12.92 : Math.pow((x + .055) / 1.055, 2.4));
        sh.style.setProperty('--accent-ink', .2126 * rgb[0] + .7152 * rgb[1] + .0722 * rgb[2] > .18 ? '#111111' : '#ffffff');
    }
    else {
        sh.style.removeProperty('--accent');
        sh.style.removeProperty('--accent-ink');
    } let wall = sh.querySelector('.wallpaper'); if (wall && p.backgroundMode === 'image' && typeof p.backgroundImage === 'string' && /^data:image\/jpeg;base64,[A-Za-z0-9+/=]+$/.test(p.backgroundImage)) {
        wall.style.backgroundImage = 'url("' + p.backgroundImage + '")';
        wall.style.backgroundSize = 'cover';
        wall.style.backgroundPosition = 'center';
        return;
    } if (wall && hex(p.backgroundColor)) {
        if (p.backgroundMode === 'solid')
            wall.style.background = p.backgroundColor;
        else if (p.backgroundMode === 'gradient' && hex(p.backgroundColor2))
            wall.style.background = `linear-gradient(125deg,${p.backgroundColor},${p.backgroundColor2})`;
    } }
    async function workspaceReset(scope) { if (!confirm(tr('Réinitialiser') + ' — ' + tr('Conserver les fiches et les fichiers') + ' ?'))
        return; try {
        let patch = {};
        if (scope === 'appearance' || scope === 'all')
            Object.assign(patch, { themeMode: 'dark', opacity: 78, blur: 4, textScale: 100, density: 'normal', accent: '', backgroundMode: 'default', backgroundColor: '', backgroundColor2: '', backgroundImage: '', animations: true, animationMs: 300 });
        if (scope === 'all')
            Object.assign(patch, { language: 'fr', timezone: '', dateFormat: 'locale', weekStart: '1', defaultCurrency: 'EUR', dashboard: Object.keys(dashboardLabels).slice(0, 8).map(kind => ({ kind, width: 1, height: 1 })), moduleDefaults: {}, activeCampaign: '', documentLimitMiB: 32, chronoIdleDays: '30', historySearch: false, historyRecords: false, browserNotices: false, mailEnabled: false, quietEnabled: false, savedViews: [], integrityFrequency: 'weekly', journalRetentionDays: '0' });
        if (extendedDefaults[scope]) {
            patch.moduleDefaults = { ...(preferences.moduleDefaults || {}) };
            delete patch.moduleDefaults[scope];
            for (let w of wins())
                if (w.kind === scope && !w.target) {
                    for (let [f] of extendedDefaults[scope])
                        delete w[f];
                    if (scope === 'timeline')
                        w.chronoFrom = w.chronoTo = '';
                }
        }
        if (workspaceDirectoryKinds.includes(scope)) {
            patch.moduleDefaults = { ...(preferences.moduleDefaults || {}) };
            delete patch.moduleDefaults[scope];
            for (let w of wins())
                if (w.kind === scope) {
                    delete w.view;
                    for (let k of Object.keys(w).filter(x => x.startsWith('dir')))
                        delete w[k];
                    w.filter = '';
                }
        }
        if (scope === 'desktop' || scope === 'all') {
            let reset = initial(3);
            reset.dark = st().dark;
            if (scope === 'desktop')
                reset.pins = st().pins;
            states[3] = reset;
            patch.desktop = structuredClone(reset);
            patch.dark = reset.dark;
        }
        await saveProfilePatch(patch);
        render();
        toast(tr('Enregistrement effectué'));
    }
    catch (e) {
        onError(e);
    } }
    async function workspaceAction(a, b, c, d, el) { try {
        switch (a) {
            case 'module-save-defaults': {
                let w = getActual(b);
                if (w && extendedDefaults[w.kind] && !w.target) {
                    let m = Object.fromEntries(extendedDefaults[w.kind].map(([f, l, def, vs]) => [f, vs.some(([v]) => v === w[f]) ? w[f] : def]));
                    await saveProfilePatch({ moduleDefaults: { ...(preferences.moduleDefaults || {}), [w.kind]: m } });
                    toast(tr('Enregistrement effectué'));
                    render();
                }
                return true;
            }
            case 'archive-page':
            case 'archive-clear':
            case 'archive-select-page':
            case 'archive-restore': {
                let w = getActual(b);
                if (!w)
                    return true;
                let sel = archiveSelection(w);
                if (a === 'archive-page')
                    w.archivePage = c;
                else if (a === 'archive-clear')
                    sel.clear();
                else if (a === 'archive-select-page') {
                    for (let { k, o } of archiveRows(w).slice((Number(w.archivePage) - 1) * 50, Number(w.archivePage) * 50)) {
                        if (sel.size >= 100)
                            break;
                        if (!activeMerge(o.id) && !sel.has(o.id))
                            sel.set(o.id, { kind: k, id: o.id, rev: o.rev });
                    }
                }
                else if (sel.size && confirm(tr('Restaurer la sélection') + ' (' + sel.size + ') ?')) {
                    await api('archives/restore', 'POST', { records: [...sel.values()] });
                    sel.clear();
                    await refreshData();
                    toast(tr('Enregistrement effectué'));
                }
                render();
                return true;
            }
            case 'wallpaper-clear':
                await saveProfilePatch({ backgroundImage: '', backgroundMode: 'default' });
                render();
                return true;
            case 'campaign-context':
                campaignContext();
                return true;
            case 'campaign-create':
                showModal({ kind: 'form', formKind: b, campaign: c });
                return true;
            case 'campaign-select': {
                let v = get('campaigns', b);
                if (v?.state === 'active' && !['Terminée', 'Abandonnée'].includes(v.status)) {
                    await saveProfilePatch({ activeCampaign: activeCampaign()?.id === b ? '' : b });
                    render();
                }
                return true;
            }
            case 'batch-import':
                batchImport(b);
                return true;
            case 'dashboard-config':
                dashboardConfigure();
                return true;
            case 'workspace-tab':
                if (b === 'system' || workspaceBranches.some(x => x[0] === b)) {
                    workspaceSettingsTab = b;
                    for (let w of wins())
                        if (w.kind === 'settings')
                            w.scroll = 0;
                    render();
                }
                return true;
            case 'workspace-reset':
                await workspaceReset(b);
                return true;
            case 'storage-summary': {
                let o = await api('storage'), fmt = n => n == null ? '—' : (Number(n) / (1 << 20)).toLocaleString(profileLocale(), { maximumFractionDigits: 2 }) + ' Mio';
                labDialog(tr('Occupation du stockage'), `<dl class="detailgrid"><dt>SQLite (${tr('Données')}, index, journal)</dt><dd>${fmt(o.logicalDatabaseBytes)}</dd><dt>WAL</dt><dd>${fmt(o['corpodex.sqlite-wal'])}</dd><dt>${tr('Documents')}</dt><dd>${fmt(o.documents)} · ${o.versions} versions</dd><dt>Index</dt><dd>${fmt(o.indexBytes)} · ${o.indexedVersions} versions</dd><dt>${tr("Journal")}</dt><dd>${fmt(o.journalBytes)} · ${o.journalRows} entrées</dd><dt>${tr("Autres pages de base")}</dt><dd>${fmt(o.otherDatabaseBytes)}</dd><dt>${tr("Pages libres ou hors objets")}</dt><dd>${fmt(o.unallocatedDatabaseBytes)}</dd><dt>${tr('Espace disponible')}</dt><dd>${fmt(o.availableBytes)}</dd></dl>`);
                return true;
            }
            case 'theme':
                preferences.themeMode = st().dark ? 'light' : 'dark';
                render();
                return true;
            default: return false;
        }
    }
    catch (e) {
        onError(e);
        return true;
    } }
    document.addEventListener('change', e => { let v = e.target.dataset.moduleDefault; if (!v)
        return; let [k, f] = v.split(':'); preferences.moduleDefaults = { ...(preferences.moduleDefaults || {}), [k]: { ...(preferences.moduleDefaults?.[k] || {}), [f]: e.target.value } }; for (let w of wins())
        if (w.kind === k && (!extendedDefaults[k] || !w.target)) {
            w[f] = e.target.value;
            w.dirPage = '1';
            if (f === 'chronoScale')
                chronoNavigate(w, 'anchor');
            if (f === 'statTrendKind')
                w.statTrendPage = '1';
        } render(); });
    document.addEventListener('dragstart', e => { let el = e.target.closest('[data-widget-drag]'); if (el)
        e.dataTransfer.setData('application/x-corpodex-widget', el.dataset.widgetDrag); });
    document.addEventListener('dragover', e => { if (e.target.closest('[data-doc-drop]') && e.dataTransfer.types.includes('Files') || e.target.closest('[data-widget]') && e.dataTransfer.types.includes('application/x-corpodex-widget'))
        e.preventDefault(); });
    document.addEventListener('drop', e => { let el = e.target.closest('[data-doc-drop]'); if (el && e.dataTransfer.files.length) {
        e.preventDefault();
        if (e.dataTransfer.files.length > 20) {
            toast(tr('20 fichiers maximum'));
            return;
        }
        batchImport(el.dataset.docDrop, e.dataTransfer.files);
        return;
    } let widget = e.target.closest('[data-widget]'), key = e.dataTransfer.getData('application/x-corpodex-widget'); if (widget && key) {
        e.preventDefault();
        let cards = structuredClone(dashboardLayout()), i = cards.findIndex(x => x.kind === key), j = cards.findIndex(x => x.kind === widget.dataset.widget);
        if (i >= 0 && j >= 0 && i !== j) {
            cards.splice(j, 0, cards.splice(i, 1)[0]);
            preferences.dashboard = cards;
            render();
        }
    } });
    matchMedia('(prefers-color-scheme: dark)').addEventListener?.('change', () => { if (preferences.themeMode === 'auto')
        render(); });
    // Import locally; normalize to a small JPEG, never persist the source path or a remote URL.
    async function importWallpaper(file) {
        if (!file || !['image/jpeg', 'image/png', 'image/webp'].includes(file.type) || file.size > 8 * 1024 * 1024)
            throw Error(tr('Image non prise en charge (8 Mio maximum).'));
        const bmp = await createImageBitmap(file);
        try {
            if (bmp.width < 1 || bmp.height < 1 || bmp.width * bmp.height > 36000000)
                throw Error(tr('Image non prise en charge (8 Mio maximum).'));
            const canvas = document.createElement('canvas'), ctx = canvas.getContext('2d', { alpha: false });
            if (!ctx)
                throw Error(tr('Conversion indisponible'));
            let scale = Math.min(1, 1600 / Math.max(bmp.width, bmp.height));
            for (let i = 0; i < 8; i++) {
                canvas.width = Math.max(1, Math.floor(bmp.width * scale));
                canvas.height = Math.max(1, Math.floor(bmp.height * scale));
                ctx.fillStyle = '#18252d';
                ctx.fillRect(0, 0, canvas.width, canvas.height);
                ctx.drawImage(bmp, 0, 0, canvas.width, canvas.height);
                for (const q of [.8, .65, .5, .35]) {
                    const data = canvas.toDataURL('image/jpeg', q);
                    if (data.length <= 131095 && data.startsWith('data:image/jpeg;base64,')) {
                        await saveProfilePatch({ backgroundMode: 'image', backgroundImage: data });
                        render();
                        return;
                    }
                }
                scale *= .7;
            }
            throw Error(tr('Image de fond trop volumineuse'));
        }
        finally {
            bmp.close();
        }
    }
    document.addEventListener('change', e => { if (e.target.matches('[data-wallpaper]')) {
        const f = e.target.files?.[0];
        e.target.value = '';
        if (f)
            importWallpaper(f).catch(onError);
    } });
    Object.assign(enLabels, { 'Image de fond locale': 'Local wallpaper', 'JPEG optimisé, synchronisé avec le profil serveur (96 Kio maximum).': 'Optimized JPEG, synchronized with the server profile (96 KiB maximum).', 'Retirer l’image': 'Remove image', 'Image non prise en charge (8 Mio maximum).': 'Unsupported image (8 MiB maximum).', 'Conversion indisponible': 'Conversion unavailable', 'Image de fond trop volumineuse': 'Wallpaper too large', 'image de fond invalide': 'Invalid wallpaper' });
    Object.assign(enLabels, { 'Dans ton application d’authentification, crée un compte Corpodex avec la clé ci-dessous (SHA-1, 6 chiffres, 30 secondes).': 'In your authenticator app, create a Corpodex account with the key below (SHA-1, 6 digits, 30 seconds).', 'Image': 'Image' });
    // A three-way comparison uses the base actually opened, the latest server
    // version and the form's proposed values. It never writes the record itself.
    function fieldComparable(v, example) { if (Array.isArray(example))
        return Array.isArray(v) ? v.map(String) : []; return String(v ?? '').trim(); }
    function sameField(a, b) { return JSON.stringify(a) === JSON.stringify(b); }
    async function compareRecordConflict(m, form, proposed) {
        let state = draftStates.get(m), kind = collection[m.formKind];
        if (!state?.original || !m.id || modal !== m)
            return;
        let current = await api(kind + '/' + m.id);
        if (modal !== m || !form.isConnected)
            return;
        if (current.rev === state.base) {
            toast(tr('Conflit indépendant de la révision : vérifier les dépendances.'));
            return;
        }
        if (current.state !== 'active') {
            toast(tr('La fiche n’est plus active. Aucune modification appliquée.'));
            return;
        }
        const rows = [], patch = {};
        for (const [key, value] of Object.entries(proposed)) {
            if (key === 'rev')
                continue;
            const local = fieldComparable(value, value), old = fieldComparable(state.original[key], value), remote = fieldComparable(current[key], value);
            if (sameField(local, old)) {
                patch[key] = remote;
                continue;
            }
            if (sameField(remote, old) || sameField(local, remote)) {
                patch[key] = local;
                continue;
            }
            rows.push({ key, local, remote, old });
        }
        const label = k => tr(textFields[m.formKind]?.find(x => x[0] === k)?.[1] || k), show = v => Array.isArray(v) ? v.join(' · ') : String(v || '—');
        const d = labDialog(tr('Conflit de révision'), `<p>${tr('La fiche a été modifiée ailleurs. Les modifications indépendantes sont réunies ; choisis chaque valeur incompatible. Aucun enregistrement automatique.')}</p><p class="hint">${state.base} → ${current.rev}</p><form data-conflict-form>${rows.map((r, i) => `<fieldset class="conflict-field"><legend>${esc(label(r.key))}</legend><p class="hint">${tr('Version initiale')} : ${esc(show(r.old))}</p><label><input type="radio" name="conflict${i}" value="remote" required> ${tr('Version serveur')}<pre>${esc(show(r.remote))}</pre></label><label><input type="radio" name="conflict${i}" value="local" required> ${tr('Ma saisie')}<pre>${esc(show(r.local))}</pre></label></fieldset>`).join('') || `<p>${tr('Aucun champ incompatible.')}</p>`}<button type="submit" class="lab-btn primary">${tr('Appliquer à mon formulaire')}</button></form>`);
        const submit = d.querySelector('[data-conflict-form]');
        submit.onsubmit = async (ev) => {
            ev.preventDefault();
            if (modal !== m || !form.isConnected) {
                d.close();
                return;
            }
            let fd = new FormData(submit);
            for (let i = 0; i < rows.length; i++) {
                let choice = fd.get('conflict' + i);
                if (choice !== 'local' && choice !== 'remote')
                    return;
                patch[rows[i].key] = rows[i][choice];
            }
            // Recheck before rebasing; another concurrent edit must be compared again.
            try {
                const latest = await api(kind + '/' + m.id);
                if (latest.rev !== current.rev) {
                    d.close();
                    toast(tr('Nouvelle modification serveur : relance la comparaison.'));
                    return;
                }
                for (const [key, value] of Object.entries(patch)) {
                    const control = form.elements.namedItem(key);
                    if (control instanceof HTMLSelectElement) {
                        const available = new Set([...control.options].map(x => x.value));
                        if ((Array.isArray(value) ? value : [value]).some(v => v !== '' && !available.has(v))) {
                            toast(tr('Une relation a changé. Rouvre la fiche avant de résoudre le conflit.'));
                            return;
                        }
                    }
                }
                if (state.busy)
                    await state.busy;
                clearTimeout(draftTimer);
                state.base = current.rev;
                state.original = structuredClone(current);
                state.waiting = false;
                state.dirty = true;
                let index = db[kind].findIndex(x => x.id === m.id);
                if (index >= 0)
                    db[kind][index] = current;
                applyDraftFields(form, patch);
                d.close();
                toast(tr('Formulaire actualisé. Vérifie puis enregistre.'));
                draftSave(m, form);
            }
            catch (e) {
                onError(e);
            }
        };
    }
    Object.assign(enLabels, { 'Conflit de révision': 'Revision conflict', 'Conflit indépendant de la révision : vérifier les dépendances.': 'Conflict unrelated to revision: check dependencies.', 'La fiche n’est plus active. Aucune modification appliquée.': 'Record no longer active. No change applied.', 'La fiche a été modifiée ailleurs. Les modifications indépendantes sont réunies ; choisis chaque valeur incompatible. Aucun enregistrement automatique.': 'This record was edited elsewhere. Independent changes are combined; choose each conflicting value. Nothing is saved automatically.', 'Version initiale': 'Original version', 'Version serveur': 'Server version', 'Ma saisie': 'My edit', 'Aucun champ incompatible.': 'No conflicting fields.', 'Appliquer à mon formulaire': 'Apply to my form', 'Nouvelle modification serveur : relance la comparaison.': 'Another server edit occurred: compare again.', 'Formulaire actualisé. Vérifie puis enregistre.': 'Form updated. Review and save.' });
    Object.assign(enLabels, { 'Une relation a changé. Rouvre la fiche avant de résoudre le conflit.': 'A linked record changed. Reopen the form before resolving this conflict.' });
    // Chronos interactions use pointer coordinates only; never modify event records.
    let chronoDrag = null, chronoSuppress = 0, chronoPreviewTimer = 0;
    document.addEventListener('click', e => { let point = e.target.closest('[data-chrono-event]'), mini = e.target.closest('[data-chrono-mini]'); if (Date.now() < chronoSuppress && (point || mini || e.target.closest('[data-chrono-window]'))) {
        e.preventDefault();
        e.stopImmediatePropagation();
        return;
    } let close = e.target.closest('[data-chrono-close]'); if (close) {
        e.preventDefault();
        e.stopImmediatePropagation();
        let panel = close.closest('[data-chrono-preview]');
        chronoSelected.delete(panel.dataset.chronoPreview);
        panel.hidden = true;
        return;
    } if (point) {
        e.preventDefault();
        e.stopImmediatePropagation();
        clearTimeout(chronoPreviewTimer);
        let id = point.dataset.chronoEvent, wid = point.dataset.chronoOwner;
        chronoPreviewTimer = setTimeout(() => chronoPreview(getActual(wid), id), 220);
    } }, true);
    document.addEventListener('dblclick', e => { let point = e.target.closest('[data-chrono-event]'); if (point) {
        clearTimeout(chronoPreviewTimer);
        e.preventDefault();
        e.stopImmediatePropagation();
        openWin('event', point.dataset.chronoEvent);
    } }, true);
    document.addEventListener('contextmenu', e => { let point = e.target.closest('[data-chrono-event]'); if (!point || modal)
        return; e.preventDefault(); e.stopImmediatePropagation(); rememberScroll(); let r = $('#workspace').getBoundingClientRect(); orbit = { x: e.clientX - r.left, y: e.clientY - r.top, win: point.closest('.window')?.dataset.win || null, page: 'chrono-event', event: point.dataset.chronoEvent }; context = null; overview = false; render(); }, true);
    document.addEventListener('pointerdown', e => { if (e.button !== 0 || modal)
        return; let mini = e.target.closest('[data-chrono-mini]'), point = e.target.closest('[data-chrono-event]'), ch = e.target.closest('[data-chrono-window]'); if (point) {
        chronoDrag = { kind: 'event', x: e.clientX, y: e.clientY, pointer: e.pointerId };
        return;
    } if (mini) {
        let btn = e.target.closest('[data-mini-from]');
        if (!btn)
            return;
        chronoDrag = { kind: 'mini', mini, w: getActual(mini.dataset.chronoMini), first: btn, last: btn, x: e.clientX, y: e.clientY, pointer: e.pointerId };
        return;
    } if (ch && !e.target.closest('button,input,select,a')) {
        let rail = ch.querySelector('.chronoscale'), w = getActual(ch.dataset.chronoWindow);
        if (!rail || !w)
            return;
        chronoDrag = { kind: 'pan', ch, w, lo: Number(ch.dataset.chronoMin), hi: Number(ch.dataset.chronoMax), width: rail.getBoundingClientRect().width * .92, x: e.clientX, y: e.clientY, pointer: e.pointerId };
        ch.setPointerCapture?.(e.pointerId);
    } }, true);
    document.addEventListener('pointermove', e => { let d = chronoDrag; if (!d || d.pointer !== e.pointerId)
        return; if (Math.hypot(e.clientX - d.x, e.clientY - d.y) < 6 && !d.moved)
        return; d.moved = true; if (d.kind === 'mini') {
        let b = document.elementFromPoint(e.clientX, e.clientY)?.closest('[data-mini-from]');
        if (b && d.mini.contains(b))
            d.last = b;
        let a = d.first.dataset.miniFrom < d.last.dataset.miniFrom ? d.first : d.last, b2 = a === d.first ? d.last : d.first;
        d.mini.querySelectorAll('[data-mini-from]').forEach(x => x.classList.toggle('chrono-range-drag', x.dataset.miniFrom >= a.dataset.miniFrom && x.dataset.miniFrom <= b2.dataset.miniFrom));
    } if (d.kind === 'pan')
        d.ch.classList.add('chrono-panning'); }, true);
    function finishChronoDrag(e, cancel = false) { let d = chronoDrag; if (!d || d.pointer !== e.pointerId)
        return; chronoDrag = null; d.mini?.querySelectorAll('.chrono-range-drag').forEach(x => x.classList.remove('chrono-range-drag')); d.ch?.classList.remove('chrono-panning'); if (!d.moved || cancel)
        return; chronoSuppress = Date.now() + 250; if (d.kind === 'event')
        return; if (!d.w)
        return; rememberScroll(); if (d.kind === 'mini') {
        let a = [d.first.dataset.miniFrom, d.last.dataset.miniFrom].sort()[0], b = [d.first.dataset.miniTo, d.last.dataset.miniTo].sort()[1];
        chronoRange(d.w, Date.parse(a), Date.parse(b));
    }
    else if (d.kind === 'pan') {
        let delta = Math.round(-(e.clientX - d.x) / Math.max(1, d.width) * (d.hi - d.lo) / dayms) * dayms;
        chronoRange(d.w, d.lo + delta, d.hi + delta - dayms);
    } render(); }
    document.addEventListener('pointerup', e => finishChronoDrag(e), true);
    document.addEventListener('pointercancel', e => finishChronoDrag(e, true), true);
    Object.assign(enLabels, { 'actions en attente': 'pending tasks', 'Sélection personnalisée': 'Custom selection', 'Plusieurs valeurs : au moins une par catégorie ; les catégories se combinent.': 'Select any of the values within a category; categories are combined.', '40 éléments maximum par catégorie.': 'Maximum 40 items per category.', 'Cadrer le groupe': 'Fit group', 'événements': 'events', 'éléments': 'items', 'Automatique': 'Automatic', 'Sans entreprise': 'No company', 'Comparatif': 'Comparison', 'Navigation sur la période complète': 'Navigate full period', 'Période affichée': 'Displayed period', 'Cliquer ou glisser pour cadrer une période.': 'Click or drag to select a period.', 'Molette : zoom sur la date ; glisser le fond : déplacer la période. Clic : aperçu ; double-clic : fiche.': 'Wheel: zoom on date; drag background: pan period. Click: preview; double-click: open record.' });
    // Independent presentation defaults. Context, date bounds, selections and
    // graph positions are never copied into the global defaults.
    const extendedDefaults = { timeline: [['chrono', 'Présentation', 'vertical', [['vertical', 'Liste'], ['horizontal', 'Frise proportionnelle'], ['lanes', 'Comparatif']]], ['chronoScale', 'Échelle', 'all', [['all', 'Tout'], ['day', 'Jour'], ['week', 'Semaine'], ['month', 'Mois'], ['quarter', 'Trimestre'], ['year', 'Année']]], ['chronoOrigin', 'Origine', 'all', [['all', 'Toutes origines'], ['manual', 'Interactions saisies'], ['automatic', 'Événements automatiques']]], ['chronoArchived', 'Archives', 'no', [['no', 'Exclues'], ['yes', 'Incluses']]], ['chronoMini', 'Mini-frise', 'yes', [['yes', 'Afficher'], ['no', 'Masquer']]], ['chronoIdle', 'Inactivité historique', 'no', [['yes', 'Afficher'], ['no', 'Masquer']]]], relations: [['graphLayout', 'Disposition', 'radial', [['radial', 'Radial'], ['organic', 'Organique'], ['structured', 'Structuré']]], ['graphLayer', 'Relations', 'all', [['all', 'Tous les liens'], ['current', 'Actuels'], ['history', 'Historiques'], ['companies', 'Interentreprises']]], ['graphDepth', 'Profondeur', '1', [['1', '1'], ['2', '2'], ['3', '3'], ['all', 'Sans limite de profondeur']]], ['graphArchived', 'Archives', 'no', [['no', 'Exclues'], ['yes', 'Incluses']]], ['graphCollapse', 'Regroupement', 'no', [['no', 'Non'], ['yes', 'Oui']]]], agenda: [['agendaMode', 'Présentation', 'month', [['month', 'Mois'], ['week', 'Semaine'], ['day', 'Jour'], ['list', 'Liste']]]], statistics: [['statTab', 'Onglet initial', 'summary', [['summary', 'Synthèse'], ['companies', 'Entreprises'], ['contacts', 'Contacts'], ['events', 'Interactions'], ['recruitment', 'Recrutement'], ['campaigns', 'Campagnes']]], ['statTrendKind', 'Évolution cumulée', 'companies', ['companies', 'contacts', 'offers', 'apps', 'events', 'tasks', 'docs', 'campaigns'].map(k => [k, dashboardLabels[k] || k])]] };
    function extendedDefaultControls(k) { let m = preferences.moduleDefaults?.[k] || {}, name = tr(modules.find(x => x[0] === k)?.[1] || k); return `<div class="module-default"><b>${esc(name)}</b><div class="row wrap">${extendedDefaults[k].map(([f, l, def, values]) => `<label>${esc(tr(l))}<select data-module-default="${k}:${f}">${values.map(([v, t]) => `<option value="${esc(v)}" ${(m[f] || def) === v ? 'selected' : ''}>${esc(tr(t))}</option>`).join('')}</select></label>`).join('')}${btn(tr('Réinitialiser'), 'workspace-reset:' + k, 'reset')}</div></div>`; }
    function moduleDefaultButton(w) { return extendedDefaults[w.kind] && !w.target ? btn(tr('Mémoriser par défaut'), 'module-save-defaults:' + w.id, 'check') : ''; }
    const archiveSelections = new Map();
    function archiveSelection(w) { if (!archiveSelections.has(w.id))
        archiveSelections.set(w.id, new Map()); return archiveSelections.get(w.id); }
    function archiveRows(w) { return Object.keys(singular).flatMap(k => db[k].filter(o => o.state !== 'active' && (!w.archiveKind || w.archiveKind === k) && (!w.archiveState || w.archiveState === o.state) && (!w.archiveQuery || match([o.name, o.title, o.first, o.last, o.tag, o.id, ...(o.tags || [])].filter(Boolean).join(' '), w.archiveQuery))).map(o => ({ k, o }))).sort((a, b) => String(b.o.updated || '').localeCompare(String(a.o.updated || '')) || a.o.id.localeCompare(b.o.id)); }
    function archiveCenter(w) { let a = archiveRows(w), pages = Math.max(1, Math.ceil(a.length / 50)), p = Math.max(1, Math.min(pages, Number(w.archivePage) || 1)); w.archivePage = String(p); let selection = archiveSelection(w); for (let [id, r] of selection) {
        let o = get(r.kind, id);
        if (!o || o.state === 'active' || activeMerge(id))
            selection.delete(id);
    } let rows = a.slice((p - 1) * 50, p * 50); return header(tr('Archives et corbeille'), a.length + ' ' + tr('éléments')) + `<div class="row wrap archive-controls"><label>${tr('Recherche')} <input data-archive-field="${w.id}:archiveQuery" value="${esc(w.archiveQuery || '')}" maxlength="200"></label><label>${tr('Type')} <select data-archive-field="${w.id}:archiveKind"><option value="">${tr('Tous')}</option>${Object.keys(singular).map(k => `<option value="${k}" ${w.archiveKind === k ? 'selected' : ''}>${esc(tr(modules.find(x => x[0] === k)?.[1] || dashboardLabels[k] || k))}</option>`).join('')}</select></label><label>${tr('État')} <select data-archive-field="${w.id}:archiveState">${[['', 'Tous'], ['archived', 'Archivé'], ['trash', 'Corbeille']].map(([v, l]) => `<option value="${v}" ${(w.archiveState || '') === v ? 'selected' : ''}>${tr(l)}</option>`).join('')}</select></label></div><div class="row wrap">${btn(tr('Sélectionner la page'), 'archive-select-page:' + w.id, 'check')}${btn(tr('Vider la sélection'), 'archive-clear:' + w.id, 'close')}<b>${selection.size}/100 ${tr('sélectionnés')}</b>${selection.size ? btn(tr('Restaurer la sélection'), 'archive-restore:' + w.id, 'reset', 'primary') : ''}</div><div class="archive-list">${rows.map(({ k, o }) => `<div class="app-card archive-row">${!activeMerge(o.id) ? `<label class="archive-check"><input type="checkbox" data-archive-select="${w.id}:${k}:${o.id}" ${selection.has(o.id) ? 'checked' : ''}> ${tr('Sélectionner')}</label>` : ''}${rowFor(k, o)}<p>${tr(o.state === 'trash' ? 'Corbeille' : 'Archivé')}</p>${activeMerge(o.id) ? btn(tr('Fiche conservée'), 'open:' + singular[k] + ':' + activeMerge(o.id).keep, 'arrow') + btn(tr('Annuler la fusion'), 'relation-undo:' + activeMerge(o.id).id, 'reset') : btn(tr('Restaurer'), 'record-state:' + singular[k] + ':' + o.id + ':active', 'reset') + (o.state === 'trash' ? btn(tr('Supprimer définitivement'), 'record-purge:' + singular[k] + ':' + o.id, 'close') : '')}</div>`).join('') || empty(tr('Aucune archive'))}</div><div class="row">${p > 1 ? btn(tr('Précédent'), 'archive-page:' + w.id + ':' + (p - 1), 'arrow') : ''}<small>${p}/${pages}</small>${p < pages ? btn(tr('Suivant'), 'archive-page:' + w.id + ':' + (p + 1), 'arrow') : ''}</div>`; }
    function dateTimeLabel(t) { if (!t || String(t).startsWith('0001-01-01'))
        return '—'; try {
        let d = new Date(t);
        return preferences.dateFormat === 'iso' ? d.toISOString() : d.toLocaleString(profileLocale(), preferences.timezone ? { timeZone: preferences.timezone } : undefined);
    }
    catch {
        return String(t);
    } }
    async function diagnosticPanel() { const d = labDialog(tr('Diagnostic'), `<p class="hint">${tr('Le diagnostic planifié vérifie la base et les originaux sans bloquer les écritures métier. Un résultat devenu obsolète est ignoré.')}</p><div data-diagnostic-body role="status">${tr('Chargement…')}</div><div class="row wrap"><button class="lab-btn primary" data-diagnostic-run>${tr('Lancer un diagnostic')}</button><button class="lab-btn" data-diagnostic-refresh>${tr('Actualiser')}</button></div>`), box = d.querySelector('[data-diagnostic-body]'), run = d.querySelector('[data-diagnostic-run]'); let timer = 0, seq = 0; const paint = j => { let r = j.report || {}, labels = { sqlite: 'SQLite', records: 'Fiches', versions: 'Versions', archived: 'Archivé', trash: 'Corbeille', foreignKeys: 'Clés étrangères invalides', semanticLinkIssues: 'Liens incohérents', brokenFileReferences: 'Références de fichiers invalides', missingTypedRows: 'Fiches métier manquantes', wrongTypedRows: 'Types incohérents', missingIndex: 'Index manquants', extraIndex: 'Index superflus', missingCurrentVersions: 'Révisions courantes absentes', checkedBlobs: 'Originaux contrôlés' }; box.innerHTML = `<p><b>${tr(({ running: 'Diagnostic en cours', complete: 'Diagnostic terminé', stale: 'Résultat obsolète', error: 'Diagnostic impossible' })[j.state] || 'État inconnu')}</b> · ${esc(dateTimeLabel(j.finished))}</p>${j.state !== 'complete' ? `<p class="hint">${tr('Dernier résultat connu, non actualisé.')}</p>` : ''}${Object.hasOwn(r, 'critical') ? `<p>${tr(r.critical ? 'Anomalie critique détectée' : 'Aucune anomalie critique détectée')}</p>` : ''}<dl class="detailgrid">${Object.entries(labels).filter(([k]) => Object.hasOwn(r, k)).map(([k, l]) => `<dt>${tr(l)}</dt><dd>${esc(String(r[k]))}</dd>`).join('')}</dl>${Array.isArray(r.documentIssues) ? `<h3>${tr('Anomalies documentaires')} · ${r.documentIssues.length}</h3>${r.documentIssues.slice(0, 50).map(o => `<p class="hint">${esc(o.kind)} · ${esc(o.hash || o.path || '')}</p>`).join('')}${r.documentIssues.length > 50 ? `<p>${tr('50 premiers résultats affichés.')}</p>` : ''}` : ''}`; run.disabled = j.state === 'running'; }; async function refresh() { clearTimeout(timer); let n = ++seq; try {
        let j = await api('integrity/status');
        if (!d.isConnected || n !== seq)
            return;
        paint(j);
        if (j.state === 'running')
            timer = setTimeout(refresh, 1000);
    }
    catch (e) {
        if (d.isConnected)
            box.textContent = tr(e.message);
    } } ; run.onclick = async () => { run.disabled = true; try {
        await api('integrity/run', 'POST', {});
        await refresh();
    }
    catch (e) {
        d.querySelector('.lab-error').textContent = tr(e.message);
        await refresh();
    } }; d.querySelector('[data-diagnostic-refresh]').onclick = refresh; d.addEventListener('close', () => clearTimeout(timer)); await refresh(); }
    async function journalPanel() { let d = labDialog(tr('Journal'), `<form><div class="row wrap"><label>${tr('Action')} <select name="action"><option value="">${tr('Toutes')}</option></select></label><label>${tr('Du')} <input type="date" name="from"></label><label>${tr('Au')} <input type="date" name="to"></label><label>${tr('Identifiant de fiche')} <input name="id" maxlength="36"></label></div><button class="lab-btn primary" type="submit">${tr('Appliquer les filtres')}</button></form><div data-journal-rows>${tr('Chargement…')}</div><div class="row"><button class="lab-btn" data-journal-prev disabled>${tr('Précédent')}</button><button class="lab-btn" data-journal-next disabled>${tr('Suivant')}</button></div>`), f = d.querySelector('form'), box = d.querySelector('[data-journal-rows]'), prev = d.querySelector('[data-journal-prev]'), next = d.querySelector('[data-journal-next]'); let filters = new URLSearchParams(), cursors = [''], index = 0, seq = 0, following = 0; async function load() { let n = ++seq; prev.disabled = next.disabled = true; let q = new URLSearchParams(filters); if (cursors[index])
        q.set('before', cursors[index]); try {
        let r = await api('journal/query?' + q);
        if (!d.isConnected || n !== seq)
            return;
        let a = f.elements.action, value = a.value;
        a.innerHTML = `<option value="">${tr('Toutes')}</option>` + r.actions.map(x => `<option value="${esc(x)}">${esc(tr(x))}</option>`).join('');
        a.value = value;
        following = r.next;
        box.innerHTML = `<div class="journal-table"><table><thead><tr>${['Date', 'Action', 'Identifiant de fiche', 'Détail'].map(x => `<th>${tr(x)}</th>`).join('')}</tr></thead><tbody>${r.entries.map(o => `<tr><td>${esc(dateTimeLabel(o.at))}</td><td>${esc(tr(o.action))}</td><td>${esc(o.id)}</td><td>${esc(o.detail)}</td></tr>`).join('')}</tbody></table></div>` + (r.entries.length ? '' : empty(tr('Aucun résultat')));
        prev.disabled = index === 0;
        next.disabled = !following;
        d.querySelector('.lab-error').textContent = '';
    }
    catch (e) {
        d.querySelector('.lab-error').textContent = tr(e.message);
    } } labForm(d, async (fd) => { filters = new URLSearchParams([...fd].filter(([k, v]) => v)); index = 0; cursors = ['']; await load(); }); next.onclick = () => { if (following) {
        cursors = cursors.slice(0, index + 1);
        cursors.push(String(following));
        index++;
        load();
    } }; prev.onclick = () => { if (index) {
        index--;
        load();
    } }; await load(); }
    document.addEventListener('change', e => { let el = e.target; if (el.dataset.archiveField) {
        let [id, k] = el.dataset.archiveField.split(':'), w = getActual(id);
        if (w) {
            w[k] = el.value;
            w.archivePage = '1';
            render();
        }
    }
    else if (el.dataset.archiveSelect) {
        let [id, k, oid] = el.dataset.archiveSelect.split(':'), w = getActual(id), o = get(k, oid);
        if (!w || !o)
            return;
        let sel = archiveSelection(w);
        if (el.checked) {
            if (sel.size >= 100) {
                el.checked = false;
                toast(tr('100 éléments maximum.'));
                return;
            }
            sel.set(oid, { kind: k, id: oid, rev: o.rev });
        }
        else
            sel.delete(oid);
        render();
    } });
    document.addEventListener('contextmenu', e => { let el = e.target.closest('.overview .preview[data-a^="focus:"]'); if (!el || modal)
        return; e.preventDefault(); e.stopImmediatePropagation(); let id = el.dataset.a?.split(':')[1]; if (!findWin(id))
        return; let r = $('#workspace').getBoundingClientRect(); context = { win: id, x: Math.max(4, Math.min(r.width - 230, e.clientX - r.left)), y: Math.max(4, Math.min(r.height - 190, e.clientY - r.top)) }; orbit = null; overview = false; render(); }, true);
    boot();
})();
