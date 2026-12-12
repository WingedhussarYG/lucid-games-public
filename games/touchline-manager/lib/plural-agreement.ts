// Number agreement for translated counts ("1 people" → "1 person", "3 injury" → "3 injuries"). Shared; no imports.
// Korean '{0}명' / '{0}건' strings have one form, so the catalogue target has one form too ("{0} people"). Call
// agreeCounts(text, locale) on the translated text: every standalone integer followed by a known noun gets the right
// singular/plural form for that number. Only whole words in the table change; "U21 players", "1.5 points", "2/3 matches"
// and scores are left alone. Japanese, Chinese and Korean have no plural and pass through unchanged.
type Pairs=Record<string,string>;// singular → plural
const EN:Pairs={person:'people',player:'players',match:'matches',point:'points',day:'days',year:'years',week:'weeks',month:'months',season:'seasons',win:'wins',draw:'draws',loss:'losses',time:'times',shot:'shots',club:'clubs',team:'teams',candidate:'candidates',item:'items',recovery:'recoveries',starter:'starters',area:'areas',injury:'injuries',replacement:'replacements',goal:'goals',game:'games',offer:'offers',report:'reports',minute:'minutes',hour:'hours',round:'rounds',career:'careers',qualifier:'qualifiers',appearance:'appearances',assist:'assists',entry:'entries',place:'places',slot:'slots',payment:'payments',instalment:'instalments',observation:'observations',successor:'successors',gap:'gaps',role:'roles',plan:'plans',scout:'scouts',bid:'bids',stage:'stages',action:'actions'};
const FR:Pairs={personne:'personnes',joueur:'joueurs',match:'matchs',point:'points',jour:'jours',an:'ans',semaine:'semaines',saison:'saisons',victoire:'victoires',défaite:'défaites',tir:'tirs',club:'clubs',candidat:'candidats',but:'buts',titulaire:'titulaires',année:'années',offre:'offres',heure:'heures',minute:'minutes',élément:'éléments',récupération:'récupérations',domaine:'domaines',carrière:'carrières',remplacement:'remplacements',paiement:'paiements',rapport:'rapports',équipe:'équipes',observation:'observations',successeur:'successeurs',rôle:'rôles',tour:'tours',blessure:'blessures'};
const DE:Pairs={Person:'Personen',Spiel:'Spiele',Punkt:'Punkte',Tag:'Tage',Jahr:'Jahre',Woche:'Wochen',Saison:'Saisons',Sieg:'Siege',Tor:'Tore',Schuss:'Schüsse',Kandidat:'Kandidaten',Klub:'Klubs',Verein:'Vereine',Verletzung:'Verletzungen',Angebot:'Angebote',Bericht:'Berichte',Stunde:'Stunden',Monat:'Monate',Mensch:'Menschen',Beobachtung:'Beobachtungen',Rolle:'Rollen',Runde:'Runden',Zahlung:'Zahlungen',Niederlage:'Niederlagen',Eintrag:'Einträge',Bereich:'Bereiche'};
const ES:Pairs={persona:'personas',jugador:'jugadores',partido:'partidos',punto:'puntos',día:'días',año:'años',semana:'semanas',temporada:'temporadas',tiro:'tiros',victoria:'victorias',empate:'empates',derrota:'derrotas',club:'clubes',candidato:'candidatos',gol:'goles',titular:'titulares',vez:'veces',oferta:'ofertas',informe:'informes',hora:'horas',mes:'meses',lesión:'lesiones',elemento:'elementos',observación:'observaciones',sucesor:'sucesores',rol:'roles',ronda:'rondas',pago:'pagos',equipo:'equipos',carrera:'carreras'};
const TABLE:Record<string,Pairs>={en:EN,fr:FR,de:DE,es:ES};
type Prepared={re:RegExp;form:Map<string,[string,string]>};
const prepared=new Map<string,Prepared|null>();
function prep(lang:string):Prepared|null{
 if(prepared.has(lang))return prepared.get(lang)!;
 const pairs=TABLE[lang];if(!pairs){prepared.set(lang,null);return null;}
 const form=new Map<string,[string,string]>();
 for(const [s,p] of Object.entries(pairs)){form.set(s,[s,p]);form.set(p,[s,p]);const cs=s[0].toUpperCase()+s.slice(1),cp=p[0].toUpperCase()+p.slice(1);if(cs!==s){form.set(cs,[cs,cp]);form.set(cp,[cs,cp]);}}
 const words=[...form.keys()].sort((a,b)=>b.length-a.length).map(w=>w.replace(/[.*+?^${}()|[\]\\]/g,'\\$&'));
 // a whole integer, not part of "U21", "1.5", "2/3", "3-1", "1,000" handled as one number
 const re=new RegExp(`(?<![\\p{L}\\p{N}.,:/\\-])(\\d{1,3}(?:,\\d{3})*|\\d+)(\\s+)(${words.join('|')})(?![\\p{L}\\p{N}])`,'gu');
 const out={re,form};prepared.set(lang,out);return out;
}
const singularFor=(lang:string,n:number)=>lang==='fr'?n<2:n===1;
export function agreeCounts(text:string,locale:string):string{
 const lang=locale.slice(0,2).toLowerCase(),p=/\d/.test(text)?prep(lang):null;if(!p)return text;
 return text.replace(p.re,(all,num:string,space:string,word:string)=>{const f=p.form.get(word);if(!f)return all;const n=Number(num.replace(/,/g,''));return num+space+(singularFor(lang,n)?f[0]:f[1]);});
}
