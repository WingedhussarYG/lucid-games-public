// Synthetic data for transfer regression tests; never a real account save.
import fs from 'node:fs';import {startCareer} from '../lib/career';export function fixture(sandbox:boolean){return startCareer(JSON.parse(fs.readFileSync('public/data/football.json','utf8')),'359','Transfer QA','Transfer QA',{mode:'owner',sandbox,job:'club',nation:'ENG',style:'corporate',wealth:3});}
