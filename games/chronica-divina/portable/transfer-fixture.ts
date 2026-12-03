// Synthetic data for transfer regression tests; never a real account save.
import {initial} from '../lib/engine';export function fixture(sandbox:boolean){return {...initial(Date.now(),123),sandbox};}
