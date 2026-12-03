// Synthetic data for transfer regression tests; never a real account save.
import fs from 'node:fs';import {createGame} from '../lib/game';export function fixture(sandbox:boolean){return createGame(JSON.parse(fs.readFileSync('public/data/football.json','utf8')),{manager:'Transfer QA',team:'agl-12',mode:'manager',sandbox});}
