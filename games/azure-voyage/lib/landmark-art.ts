// Stable landmark IDs keep artwork independent of saved discovery indices.
// Retired duplicate/fictitious landmarks remain archived, not newly illustrated.
const illustratedLandmarks=new Set([
 'ha-long','longdong','fuji','xian-wall','pisa-tower','vesuvius','winter-palace',
 'osaka-castle','hallasan','kilimanjaro','aconcagua','jebel-musa','dover-cliffs',
 'pamukkale','eyjafjallajokull','sri-pada','krakatoa','mosquito-bay','cao-grande',
 'amazon','rio-plata','mississippi','djenne','ganges','pinatubo','yangtze-river',
 'st-helens','mekong','baoen','yellow-crane','aso','samarra','mont-saint-michel',
 'denali','yellow-river','vinson','gongju','petra','borobudur','sugarloaf','niagara',
 'teide','ancient-atlantis','ancient-lemuria','ancient-mu',
]);
const ancientLandmarks=new Set(['ancient-atlantis','ancient-lemuria','ancient-mu']);
export const landmarkImage=(id:string)=>ancientLandmarks.has(id)?`/images/v50/${id}.webp`:id==='nile-river'?'/images/v38/nile-river.webp':illustratedLandmarks.has(id)?`/images/v33/landmarks/${id}.webp`:undefined;
