import {schema} from './game';
export function validatePortableState(state:unknown){schema.parse(state);}
