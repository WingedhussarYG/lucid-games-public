// Check native save shape before touching the local database.
export function validatePortableState(state:unknown){const s=state as any;if(!s||!(['historical','modern'].includes(s.era)&&s.progress?.historical&&s.progress?.modern&&s.devProgress?.historical&&s.devProgress?.modern&&Array.isArray(s.history)))throw Error('Invalid game state');}
