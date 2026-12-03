// Synthetic data for transfer regression tests; never a real account save.
import {freshState} from '../lib/state';import {CATALOG} from '../lib/catalog.server';export function fixture(sandbox:boolean){return {...freshState(CATALOG),sandbox,pvpRoomId:'online-room-test'};}
