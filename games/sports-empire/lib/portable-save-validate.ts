// Check native save shape before touching the local database.
export function validatePortableState(state:unknown){const s=state as any;if(!s||!(typeof s.name==='string'&&Number.isFinite(s.week)&&Number.isFinite(s.cash)&&Array.isArray(s.clubs)&&Array.isArray(s.links)&&Array.isArray(s.ledger)&&Array.isArray(s.pending)))throw Error('Invalid game state');}
