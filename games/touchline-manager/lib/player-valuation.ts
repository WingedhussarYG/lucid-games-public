// Backlog MK-04 — a player's price from contract, rights and team need. Shared by the five club games; no imports.
// Copy to <game>/lib/player-valuation.ts. The game supplies the sport-specific pieces through ValuationInput
// (base value scale, peak ages, which rights exist) and keeps its own registration / tax / cap / bonus checks:
// this module only prices. Users and AI clubs must call the same function with the same kind of input.
//
// value = base × contract × rights × need
// - base: the game's own market value (e.g. Player.value) — this module does not invent a new price scale.
// - contract: fewer years left → cheaper (a player 6 months from free agency is worth a fraction of one with 4 years).
//   A club extension option counts as extra control. A release clause caps the asking price.
// - rights: sell-on percentage owed to a former club lowers what the seller keeps; buyback / matching rights add a little.
// - need: the SELLER asks more for a starter in a thin position and less for surplus; the BUYER's need raises the
//   most it is willing to pay (used by AI bids and by the "fair range" shown to the user), never the seller's ask.
// Every factor is returned with a Korean label so the screen can explain the price (translations in *.locales.json).

export type ValuationInput={
 base:number;age:number;peak:[number,number];
 /** years left on the current contract (0 = expiring now / free agent) */
 yearsLeft:number;
 option?:boolean;releaseClause?:number;sellOnPct?:number;buyback?:boolean;
 /** -1 (surplus) … 0 (normal) … 1 (irreplaceable starter) from the seller's squad */
 sellerNeed?:number;
 /** -1 (no use) … 0 … 1 (fills the buyer's biggest gap) */
 buyerNeed?:number;
 /** free agent: no fee at all, only wage and signing bonus matter */
 free?:boolean;
};
export type Factor={key:'contract'|'option'|'sell-on'|'buyback'|'seller-need'|'buyer-need'|'age'|'clause';label:string;factor:number};
export type Valuation={base:number;value:number;ask:number;floor:number;buyerMax:number;factors:Factor[]};

export const FACTOR_LABEL:Record<Factor['key'],string>={contract:'남은 계약 기간',option:'구단 연장 옵션',buyback:'재매입 권리','sell-on':'재판매 배분 부담','seller-need':'판매 구단의 필요도','buyer-need':'영입 구단의 필요도',age:'나이·전성기',clause:'바이아웃 조항'};
const clamp=(n:number,a:number,b:number)=>Math.max(a,Math.min(b,n));
const round=(n:number)=>n>=1e6?Math.round(n/1e4)*1e4:n>=1e4?Math.round(n/100)*100:Math.round(n);

/** Contract factor: 0y .15, 1y .55, 2y .8, 3y .93, 4y+ 1. Interpolated for fractions of a year. */
export function contractFactor(yearsLeft:number,option=false){
 const y=Math.max(0,yearsLeft)+(option?.5:0),pts=[[0,.15],[1,.55],[2,.8],[3,.93],[4,1]];
 if(y>=4)return 1;const i=Math.floor(y),[x0,v0]=pts[i],[,v1]=pts[i+1];return v0+(v1-v0)*(y-x0);
}
/** Age factor relative to the base value: base values usually already include age, so this only bends the tails
 * (a player past his peak with a long contract is not worth the full contract factor). */
export function ageFactor(age:number,[start,end]:[number,number]){if(age<start)return 1;if(age<=end)return 1;return clamp(1-(age-end)*.07,.35,1);}

export function valuePlayer(i:ValuationInput):Valuation{
 const factors:Factor[]=[];
 const base=Math.max(0,i.base);
 if(i.free){const buyerMax=round(base*.1*(1+clamp(i.buyerNeed||0,-1,1)*.2));return {base,value:0,ask:0,floor:0,buyerMax,factors:[{key:'contract',label:FACTOR_LABEL.contract,factor:0}]};}
 const c=contractFactor(i.yearsLeft,i.option);factors.push({key:'contract',label:FACTOR_LABEL.contract,factor:c});
 if(i.option)factors.push({key:'option',label:FACTOR_LABEL.option,factor:contractFactor(i.yearsLeft,true)/Math.max(.01,contractFactor(i.yearsLeft))});
 const a=ageFactor(i.age,i.peak);if(a!==1)factors.push({key:'age',label:FACTOR_LABEL.age,factor:a});
 let value=base*c*a;
 if(i.sellOnPct){const f=1+clamp(i.sellOnPct,0,50)/100*.6;factors.push({key:'sell-on',label:FACTOR_LABEL['sell-on'],factor:f});value*=f;}
 if(i.buyback){factors.push({key:'buyback',label:FACTOR_LABEL.buyback,factor:.92});value*=.92;}
 const sNeed=clamp(i.sellerNeed||0,-1,1),sf=1+(sNeed>0?sNeed*.35:sNeed*.15);
 if(sNeed)factors.push({key:'seller-need',label:FACTOR_LABEL['seller-need'],factor:sf});
 let ask=value*sf;
 if(i.releaseClause&&i.releaseClause>0&&ask>i.releaseClause){ask=i.releaseClause;factors.push({key:'clause',label:FACTOR_LABEL.clause,factor:i.releaseClause/Math.max(1,value*sf)});}
 const bNeed=clamp(i.buyerNeed||0,-1,1),bf=1+bNeed*.2;if(bNeed)factors.push({key:'buyer-need',label:FACTOR_LABEL['buyer-need'],factor:bf});
 return {base,value:round(value),ask:round(ask),floor:round(ask*.85),buyerMax:round(value*bf*1.1),factors};
}

/** Need of a squad for one role, from how many usable players it has against the target count and whether the
 * player in question is one of the best `starters` in that role. Returns -1..1 (positive = needed). */
export function roleNeed(i:{count:number;target:number;rank?:number;starters?:number;leavingSoon?:number}){
 const have=i.count-(i.leavingSoon||0),gap=(i.target-have)/Math.max(1,i.target);
 const starter=i.rank!==undefined&&i.starters!==undefined&&i.rank<i.starters;
 return clamp(gap*1.5+(starter?.45:i.rank!==undefined?-.2:0),-1,1);
}
