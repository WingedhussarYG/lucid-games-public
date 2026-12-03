import type {Game} from './game.ts';
export const MAX_ACCOUNT_LEVEL=50;
export const accountLevel=(s:Pick<Game,'xp'>)=>Math.min(MAX_ACCOUNT_LEVEL,1+Math.floor(Math.sqrt(s.xp/250)));
