import roster from './officer-roster.json';
export type Officer={id:string;name:string;nation:string;type:'captain'|'admiral';level:number;title:string;stat:'hp'|'damage'|'speed'|'range'|'reload';value:number;description:string;price:number;shipId?:string;portrait?:string};
// Officer IDs, prices and bonuses survive catalogue reorderings. Ship specialties
// were migrated once by identity; a captain ID is never interpreted as a tier.
export const OFFICERS:Officer[]=roster as Officer[];
