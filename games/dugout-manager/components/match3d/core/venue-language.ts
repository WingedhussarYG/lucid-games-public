// Brand identity order follows Sports Empire's corporate directory. These are
// painted into the venue, independent of commentary and interface translations.
export const sponsors:Record<string,string[]>={
 en:['Hanseong Technology','Daehan Mobility','Northstar Capital','Kensei Industries','Valmont Group','Meridian Media','Samyeong Group','GL Group'],
 ko:['한성 테크놀로지','대한 모빌리티','노스스타 캐피털','켄세이 산업','발몽 그룹','메리디언 미디어','삼영그룹','지엘그룹'],
 ja:['ハンソン・テクノロジー','テハン・モビリティ','ノーススター・キャピタル','ケンセイ産業','ヴァルモン・グループ','メリディアン・メディア','サミョングループ','ジーエルグループ'],
 zh:['汉星科技','大韩出行','北极星资本','健成工业','瓦尔蒙集团','子午线传媒','三荣集团','吉尔集团'],
 tw:['漢星科技','大韓交通','北極星資本','健成工業','瓦爾蒙集團','子午線傳媒','三榮集團','吉爾集團'],
 es:['Tecnología Hanseong','Movilidad Daehan','Capital Northstar','Industrias Kensei','Grupo Valmont','Medios Meridian','Grupo Samyeong','Grupo GL'],
 de:['Hanseong Technologie','Daehan Mobilität','Northstar Kapital','Kensei Industrie','Valmont Gruppe','Meridian Medien','Samyeong Gruppe','GL Gruppe'],
 fr:['Technologies Hanseong','Mobilité Daehan','Capital Northstar','Industries Kensei','Groupe Valmont','Médias Meridian','Groupe Samyeong','Groupe GL'],
 it:['Tecnologie Hanseong','Mobilità Daehan','Capitale Northstar','Industrie Kensei','Gruppo Valmont','Media Meridian','Gruppo Samyeong','Gruppo GL'],
 pt:['Tecnologia Hanseong','Mobilidade Daehan','Capital Northstar','Indústrias Kensei','Grupo Valmont','Mídia Meridian','Grupo Samyeong','Grupo GL'],
 nl:['Hanseong Technologie','Daehan Mobiliteit','Northstar Kapitaal','Kensei Industrie','Valmont Groep','Meridian Media','Samyeong Groep','GL Groep'],
 tr:['Hanseong Teknoloji','Daehan Ulaşım','Northstar Sermaye','Kensei Sanayi','Valmont Grubu','Meridian Medya','Samyeong Grubu','GL Grubu'],
 ar:['هانسونغ للتقنية','ديهان للنقل','نورث ستار كابيتال','صناعات كينسي','مجموعة فالمون','ميريديان للإعلام','مجموعة ساميونغ','مجموعة جي إل'],
 hi:['हानसॉन्ग टेक्नोलॉजी','डेहान मोबिलिटी','नॉर्थस्टार कैपिटल','केन्सेई उद्योग','वालमोंट समूह','मेरिडियन मीडिया','सामयॉन्ग समूह','जीएल समूह']
};
export const venueWords:Record<string,string[]>={
 en:['HOME','AWAY','INNING'],ko:['홈','원정','회'],ja:['ホーム','ビジター','回'],zh:['主队','客队','局'],tw:['主隊','客隊','局'],
 es:['LOCAL','VISITANTE'],de:['HEIM','GAST'],fr:['DOMICILE','EXTÉRIEUR'],it:['CASA','OSPITI'],pt:['CASA','VISITANTE'],
 nl:['THUIS','UIT'],tr:['EV SAHİBİ','KONUK'],ar:['المضيف','الضيف'],hi:['मेज़बान','मेहमान']
};
export function boardLanguage(league:string,national=false,association=''){
 if(national||league==='international'||league==='NAT')return 'en';
 const country=league==='external'?association.toLowerCase():league.split('.')[0];
 const map:Record<string,string>={
  eng:'en',usa:'en',sco:'en',aus:'en',rsa:'en',esp:'es',arg:'es',mex:'es',ger:'de',ita:'it',fra:'fr',por:'pt',bra:'pt',ned:'nl',bel:'nl',tur:'tr',jpn:'ja',ksa:'ar',chn:'zh',ind:'hi',kor:'ko',egy:'ar',
  aut:'de',sui:'de',alg:'ar',bhr:'ar',irq:'ar',jor:'ar',mor:'ar',oma:'ar',qat:'ar',sud:'ar',tun:'ar',uae:'ar',
  ang:'pt',bol:'es',chi:'es',col:'es',crc:'es',ecu:'es',gua:'es',hon:'es',pan:'es',par:'es',per:'es',uru:'es',ven:'es',civ:'fr',cod:'fr',hai:'fr',ncl:'fr',sen:'fr',tah:'fr',tpe:'tw',hkg:'tw',
  KDL:'ko',JDL:'ja',TDL:'tw',GLB:'en'
 };
 return map[country]||'en';
}
