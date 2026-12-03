import type {Game} from './game';
import type {Employee} from './club-office';
export const isRosterMember=(_id:string)=>false;
export const rosterMemberStaff:Employee[]=[];
export const ensureRosterMember=(game:Game)=>game;
