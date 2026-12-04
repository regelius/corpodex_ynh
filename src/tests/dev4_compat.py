"""Expected additive schema defaults, without suppressing differences in older fields."""
SCHEMA4_DEFAULTS={
 'companies':{'campaigns':[]},'offers':{'salaryNature':''},
 'apps':dict.fromkeys('salaryMin salaryMax salaryCurrency salaryPeriod salaryNature proposalMin proposalMax proposalCurrency proposalPeriod proposalNature'.split(),''),
 'events':{'milestone':'','task':''},'tasks':dict.fromkeys('repeatEvery repeatMode repeatAnchor completedDate previousTask'.split(),''),
 'campaigns':dict.fromkeys('objectiveSent objectiveInterviews objectiveOffers'.split(),'')}
def migrated(snapshot):
 return {kind:[{**SCHEMA4_DEFAULTS.get(kind,{}),**row} for row in rows] for kind,rows in snapshot.items()}
