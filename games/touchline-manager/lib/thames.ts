import type {Records} from './records';
import type {Game,Player,Team,Tactics} from './game';
import type {ClubOffice,Employee} from './club-office';
import type {Registration} from './registration';
import type {Contract} from './transfers';
import {THAMES_ID,THAMES_REVISION,THAMES_OWNER,isThames,thamesIdentity,applyThamesBranding} from './thames-identity';

export type ThamesState={
 revision:typeof THAMES_REVISION;appliedAt:string;staff:Employee[];academy:string[];
 original:{team:Team;players:Player[];office?:ClubOffice;tactics?:Tactics;registration?:Registration;contracts?:Contract[];records?:Records};
};
export function syncThamesOffice(_g:Game,_fresh=false){}
export function migrateThames(g:Game):Game{return g;}
