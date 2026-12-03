// Keep every stored numeric ID stable. Retired IDs redirect only during migration.
export const portMerges:Record<string,string>={
 '마드리드':'세비야','파리':'마르세유','코하셋':'보스턴','터코마':'시애틀',
 '부셰르':'시라즈','바고':'양곤','롭부리':'아유타야','방콕':'아유타야',
 '톈진':'베이징','인천·제물포':'서울·한양','카디스':'세비야','닝보':'항저우',
};
export const harborRelocations:Record<string,string>={
 '시라즈':'부셰르','베이징':'톈진','서울·한양':'인천·제물포','세비야':'카디스','항저우':'닝보',
};
