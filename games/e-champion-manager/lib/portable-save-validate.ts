import {validateSave} from './engine';
export function validatePortableState(state:unknown){if(!validateSave((state)))throw Error('Invalid career');}
