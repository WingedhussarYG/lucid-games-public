// Check native save shape before touching the local database.
export function validatePortableState(state:unknown){const s=state as any;if(!s||!([1,2].includes(s.version)&&Array.isArray(s.worlds)&&s.worlds.length>0&&Array.isArray(s.fleets)&&Array.isArray(s.cargo)&&Number.isFinite(s.day)&&Number.isFinite(s.credits)&&Number.isFinite(s.lastAt)))throw Error('Invalid game state');}
