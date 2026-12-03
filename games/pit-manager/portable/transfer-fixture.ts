// Synthetic data for transfer regression tests; never a real account save.
import {createGame} from '../lib/game';export function fixture(sandbox:boolean){return createGame({manager:'Transfer QA',team:'woking',mode:'owner',sandbox,wealth:3,style:'corporate'});}
