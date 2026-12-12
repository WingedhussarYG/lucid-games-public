// Unit test of the support coupon receiving helper (bundle with esbuild, run in Node). Copied next to the game's
// portable tests, so it imports ../lib/parent-support-client like board-confidence.test.ts.
import {loadFeed,readFeed,visibleCoupons,ensureParentSupport,claimCoupon,declineCoupon,sponsorPayments,claimBlock,weeksLeft,hasReceipt,SupportError,type SupportFeed,type ClubContext} from '../lib/parent-support-client';
let failed=0;const check=(ok:boolean,label:string)=>{console.log((ok?'PASS ':'FAIL ')+label);if(!ok)failed++;};
const throwsCode=(fn:()=>unknown,code:string)=>{try{fn();return false;}catch(e){return e instanceof SupportError&&e.code===code;}};
const coupon=(over:Record<string,unknown>={})=>({id:'sc-pub-abcd1234-3-1-xyz',seasonKey:'S3',edition:'public',mode:'player',game:'touchline-manager',slot:2,clubId:'club-7',clubName:'Northbank FC',amount:1500000,currency:'GBP',purpose:'capital',issuedWeek:150,expiresWeek:202,status:'pending',...over});
const feedOf=(coupons:unknown[],over:Record<string,unknown>={})=>({format:'lucid-support-coupons',version:1,edition:'public',issuer:{runId:'abcd1234-run',company:'Group',week:160},coupons,...over});
const ctx:ClubContext={edition:'public',game:'touchline-manager',mode:'player',slot:2,clubId:'club-7'};

(async()=>{
 // channel
 check(await loadFeed(undefined)===null&&await loadFeed({})===null,'no PARENT_SUPPORT -> null (feature hidden)');
 check(await loadFeed({PARENT_SUPPORT:()=>{throw Error('x');}})===null&&await loadFeed({PARENT_SUPPORT:async()=>{throw Error('x');}})===null,'channel error -> null, no throw');
 check(await loadFeed({PARENT_SUPPORT:()=>new Promise(()=>{})},30)===null,'channel timeout -> null');
 check(await loadFeed({PARENT_SUPPORT:async()=>({format:'other'})})===null,'wrong format -> null');
 const loaded=await loadFeed({PARENT_SUPPORT:async()=>feedOf([coupon({extra:1,se:{linkId:'l'}})])});
 check(!!loaded&&loaded.coupons.length===1&&!('se' in loaded.coupons[0])&&!('extra' in loaded.coupons[0]),'valid feed loads; unknown fields dropped');
 const feed=readFeed(feedOf([
  coupon(),
  coupon({id:'sc-prv-abcd1234-3-2-a',edition:'private'}),            // other edition
  coupon({id:'sc-pub-abcd1234-3-3-b',slot:3}),                        // other slot
  coupon({id:'sc-pub-abcd1234-3-4-c',clubId:'club-8'}),               // other club
  coupon({id:'sc-pub-abcd1234-3-5-d',mode:'sandbox'}),                // other mode
  coupon({id:'sc-pub-abcd1234-3-6-e',game:'dugout-manager'}),         // other game
  coupon({id:'sc-pub-abcd1234-3-7-f',status:'claimed'}),              // not pending
  coupon({id:'sc-pub-abcd1234-3-8-g',expiresWeek:160}),               // expired on the issuer's calendar
  coupon({id:'bad-id'}),                                              // id format
  coupon({id:'sc-prv-abcd1234-3-9-h'}),                               // prefix does not match edition
  coupon({id:'sc-pub-abcd1234-3-a-i',amount:99999}),                  // below minimum
  coupon({id:'sc-pub-abcd1234-3-b-j',purpose:'sponsor',years:3}),
  coupon({id:'sc-pub-abcd1234-3-c-k',purpose:'facility',facilityKey:'stadium'}),
  coupon({id:'sc-pub-abcd1234-3-d-l',purpose:'facility',facilityKey:'helipad'}),
  coupon({id:'sc-pub-abcd1234-3-e-m',purpose:'sponsor',years:9}),     // invalid years
 ]))!;
 const game:{parentSupport?:unknown}={};
 const ps=ensureParentSupport(game);
 check(ps.version===1&&Array.isArray(ps.receipts)&&ps.receipts.length===0&&game.parentSupport===ps,'old save migrates to {version:1,receipts:[]}');
 const shown=visibleCoupons(feed,ctx,ps).map(c=>c.id);
 check(shown.length===4&&shown.includes('sc-pub-abcd1234-3-1-xyz')&&shown.includes('sc-pub-abcd1234-3-b-j')&&shown.includes('sc-pub-abcd1234-3-c-k')&&shown.includes('sc-pub-abcd1234-3-d-l'),'only this edition/game/mode/slot/club pending coupons are shown ('+shown.length+')');
 check(visibleCoupons(feed,{...ctx,edition:'private'},ps).length===0,'private game sees nothing from a public feed');
 check(visibleCoupons(feed,{...ctx,owned:false},ps).length===0,'not an owner career -> nothing');
 check(visibleCoupons(readFeed(feedOf([coupon()],{edition:'private'})),ctx,ps).length===0,'feed edition mismatch -> nothing');
 check(weeksLeft(feed.coupons[0],feed)===42,'weeks left counted on issuer calendar');
 // claim capital
 const cap=feed.coupons.find(c=>c.id==='sc-pub-abcd1234-3-1-xyz')!;
 const e1=claimCoupon(ps,cap,ctx,{week:12,feed});
 check(e1.kind==='capital'&&e1.amount===1500000&&e1.currency==='GBP','capital -> add amount to budget');
 check(ps.receipts.length===1&&ps.receipts[0].id===cap.id&&ps.receipts[0].status==='claimed'&&ps.receipts[0].week===12,'claimed receipt recorded');
 check(throwsCode(()=>claimCoupon(ps,cap,ctx),'duplicate')&&throwsCode(()=>declineCoupon(ps,cap,ctx),'duplicate'),'same coupon cannot be claimed or declined twice');
 check(!visibleCoupons(feed,ctx,ps).some(c=>c.id===cap.id),'claimed coupon is no longer shown');
 // the feed can be re-read later with the same coupon still pending (Sports Empire not yet reconciled): still hidden
 check(!visibleCoupons(readFeed(feedOf([coupon()])),ctx,ensureParentSupport(game)).length,'re-read feed: receipt keeps it hidden (after ensure on the same save)');
 // sponsor
 const sp=feed.coupons.find(c=>c.purpose==='sponsor')!,e2=claimCoupon(ps,sp,ctx);
 check(e2.kind==='sponsor'&&e2.years===3&&e2.payments.length===3&&e2.payments.reduce((a,b)=>a+b,0)===sp.amount,'sponsor split sums to amount');
 const odd=sponsorPayments(1000001,3);
 check(odd[0]===333333&&odd[1]===333333&&odd[2]===333335&&odd.reduce((a,b)=>a+b,0)===1000001,'sponsor remainder goes to the last season');
 for(const y of [2,3,4,5])for(const a of [100000,123457,9999999])if(sponsorPayments(a,y).reduce((s,b)=>s+b,0)!==a)check(false,'split '+a+'/'+y);
 check(true,'sponsor split sums for 2..5 years');
 // facility
 const fk=feed.coupons.find(c=>c.facilityKey==='stadium')!,fu=feed.coupons.find(c=>c.facilityKey==='helipad')!;
 check(claimBlock(fk,ctx)===''&&claimBlock(fu,ctx)==='unknown-facility','unknown facility key is blocked');
 check(throwsCode(()=>claimCoupon(ps,fu,ctx),'unknown-facility')&&!hasReceipt(ps,fu.id),'unknown facility cannot be claimed, nothing recorded');
 check(claimBlock(fu,{...ctx,facilityKeys:['helipad']})==='','game-specific facility keys accepted');
 const e3=claimCoupon(ps,fk,ctx);check(e3.kind==='facility'&&e3.facilityKey==='stadium','facility -> earmarked for that facility');
 const r=declineCoupon(ps,fu,ctx,{week:13});check(r.status==='declined'&&ps.receipts.at(-1)!.id===fu.id,'decline records a declined receipt (newest last, as Sports Empire reads the last 60)');
 // other save
 check(throwsCode(()=>claimCoupon(ensureParentSupport({}),cap,{...ctx,slot:1}),'invalid'),'claim refused for another slot');
 check(throwsCode(()=>claimCoupon(ensureParentSupport({}),cap,ctx,{feed:readFeed(feedOf([],{issuer:{runId:'r',company:'c',week:202}}))!}),'not-claimable'),'claim refused once past expiry on the issuer calendar');
 // corrupt stored receipts are cleaned, valid kept
 const g2={parentSupport:{version:1,receipts:[{id:'sc-pub-x',status:'claimed'},{id:5},{id:'sc-pub-y',status:'odd'}]}};
 check(ensureParentSupport(g2).receipts.length===1,'malformed receipts dropped on load');
 const g3={parentSupport:{version:1,receipts:[{id:'sc-pub-x',status:'claimed',week:3}]}},same=g3.parentSupport;
 check(ensureParentSupport(g3)===same,'a valid stored object is kept as is');
 console.log(failed?failed+' FAILED':'ALL PASS');if(failed)process.exit(1);
})();
