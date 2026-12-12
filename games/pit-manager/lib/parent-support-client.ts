// Parent-company support coupons: the receiving side shared by the five club games (no imports, pure functions).
// Copy this file to the game's lib/parent-support-client.ts unchanged. Spec: support-coupon-spec.md (same folder);
// usage and platform channel: README-parent-support.ko.md.
//
// Flow inside a club game:
//   const feed = await loadFeed(env);                       // env.PARENT_SUPPORT of the runtime; null = hide the feature
//   const ps = ensureParentSupport(gameRoot);               // gameRoot.parentSupport (e-Champion: state.parentSupport)
//   const list = visibleCoupons(feed, ctx, ps);             // only coupons for this edition/game/mode/slot/club, pending, unclaimed
//   const effect = claimCoupon(ps, coupon, ctx, {week});    // records the receipt; the game applies `effect` to its budget
//   declineCoupon(ps, coupon, {week});                      // records a 'declined' receipt
//   -> save the game in the same write as the budget change.
// The game never writes Sports Empire's save; Sports Empire reads the receipts from this game's save.

export const SUPPORT_FORMAT = 'lucid-support-coupons', SUPPORT_VERSION = 1;
export const CLUB_GAMES = ['touchline-manager', 'dugout-manager', 'gridiron-manager', 'pit-manager', 'e-champion-manager'] as const;
export const SUPPORT_RULES = { minAmount: 100000, sponsorYears: [2, 3, 4, 5], facilityKeys: ['stadium', 'training', 'youth'], keepReceipts: 200, idMax: 120 };

export type SupportEdition = 'public' | 'private';
export type SupportMode = 'player' | 'sandbox';
export type SupportPurpose = 'capital' | 'sponsor' | 'facility';
export type SupportCoupon = {
  id: string; seasonKey: string; edition: SupportEdition; mode: SupportMode; game: string; slot: number; clubId: string; clubName: string;
  amount: number; currency: string; purpose: SupportPurpose; issuedWeek: number; expiresWeek: number; status: 'pending';
  years?: number; facilityKey?: string;
};
export type SupportFeed = { format: typeof SUPPORT_FORMAT; version: 1; edition: SupportEdition; issuer: { runId: string; company: string; week: number }; coupons: SupportCoupon[] };
export type SupportReceipt = { id: string; status: 'claimed' | 'declined'; week?: number; amount?: number; purpose?: SupportPurpose };
export type ParentSupport = { version: 1; receipts: SupportReceipt[] };
// The save that is open now. `owned` = the user owns this club (owner career); anything else shows nothing.
// `facilityKeys` = facility keys this game understands (default stadium/training/youth); a facility coupon for another key can only be declined.
export type ClubContext = { edition: SupportEdition; game: string; mode: SupportMode; slot: number; clubId: string; owned?: boolean; facilityKeys?: readonly string[] };
export type SupportEffect =
  | { kind: 'capital'; amount: number; currency: string }
  | { kind: 'sponsor'; amount: number; currency: string; years: number; payments: number[] }   // payments[i] = income of season i+1 (sum = amount)
  | { kind: 'facility'; amount: number; currency: string; facilityKey: string };
export type SupportErrorCode = 'invalid' | 'duplicate' | 'unknown-facility' | 'not-claimable';
export class SupportError extends Error { constructor(public code: SupportErrorCode, message = code) { super(message); this.name = 'SupportError'; } }
type Env = { PARENT_SUPPORT?: unknown } | null | undefined;

const isObj = (v: unknown): v is Record<string, unknown> => !!v && typeof v === 'object' && !Array.isArray(v);
const int = (v: unknown) => typeof v === 'number' && Number.isSafeInteger(v);
const str = (v: unknown, max = 200) => typeof v === 'string' && v.length > 0 && v.length <= max;
const ID = /^sc-(pub|prv)-/;
export const prefixOf = (edition: SupportEdition) => edition === 'public' ? 'sc-pub-' : 'sc-prv-';

// One coupon as the contract defines it, or null. Unknown fields are dropped (the issuer may add some later).
export function readCoupon(raw: unknown): SupportCoupon | null {
  if (!isObj(raw)) return null;
  const c = raw;
  if (!str(c.id, SUPPORT_RULES.idMax) || !ID.test(c.id as string) || c.status !== 'pending') return null;
  if (c.edition !== 'public' && c.edition !== 'private' || c.mode !== 'player' && c.mode !== 'sandbox') return null;
  if (!str(c.game, 60) || !int(c.slot) || !str(c.clubId) || !int(c.amount) || (c.amount as number) < SUPPORT_RULES.minAmount) return null;
  if (!['capital', 'sponsor', 'facility'].includes(c.purpose as string) || !int(c.issuedWeek) || !int(c.expiresWeek)) return null;
  if (!(c.id as string).startsWith(prefixOf(c.edition))) return null;
  const out: SupportCoupon = { id: c.id as string, seasonKey: typeof c.seasonKey === 'string' ? c.seasonKey.slice(0, 20) : '', edition: c.edition, mode: c.mode, game: c.game as string,
    slot: c.slot as number, clubId: c.clubId as string, clubName: typeof c.clubName === 'string' ? c.clubName.slice(0, 120) : '', amount: c.amount as number,
    currency: typeof c.currency === 'string' && /^[A-Za-z]{2,5}$/.test(c.currency) ? c.currency : 'USD', purpose: c.purpose as SupportPurpose,
    issuedWeek: c.issuedWeek as number, expiresWeek: c.expiresWeek as number, status: 'pending' };
  if (out.purpose === 'sponsor') { if (!SUPPORT_RULES.sponsorYears.includes(c.years as number)) return null; out.years = c.years as number; }
  if (out.purpose === 'facility') { if (!str(c.facilityKey, 60)) return null; out.facilityKey = c.facilityKey as string; }
  return out;
}

// The feed object PARENT_SUPPORT returned, checked and cleaned, or null.
export function readFeed(raw: unknown): SupportFeed | null {
  if (!isObj(raw) || raw.format !== SUPPORT_FORMAT || raw.version !== SUPPORT_VERSION) return null;
  if (raw.edition !== 'public' && raw.edition !== 'private' || !isObj(raw.issuer) || !Array.isArray(raw.coupons)) return null;
  const i = raw.issuer;
  return { format: SUPPORT_FORMAT, version: 1, edition: raw.edition,
    issuer: { runId: typeof i.runId === 'string' ? i.runId.slice(0, 80) : '', company: typeof i.company === 'string' ? i.company.slice(0, 120) : '', week: int(i.week) ? i.week as number : 0 },
    coupons: raw.coupons.slice(0, 200).map(readCoupon).filter((c): c is SupportCoupon => !!c) };
}

// Ask the runtime. Never throws: a missing channel, an error, a timeout or a malformed answer give null (hide the feature).
export async function loadFeed(env: Env, timeoutMs = 8000): Promise<SupportFeed | null> {
  const fn = env && (env as { PARENT_SUPPORT?: unknown }).PARENT_SUPPORT;
  if (typeof fn !== 'function') return null;
  let timer: ReturnType<typeof setTimeout> | undefined;
  try {
    const call = Promise.resolve().then(() => (fn as () => unknown)());
    call.catch(() => {});   // a late rejection after the timeout must not become an unhandled rejection (it would stop a Node server)
    const answer = await Promise.race([call, new Promise(res => { timer = setTimeout(() => res(null), timeoutMs); })]);
    return readFeed(answer);
  } catch { return null; } finally { if (timer) clearTimeout(timer); }
}

// The receipts kept in the game's own save. Older saves have none: { version: 1, receipts: [] } is put in place.
export function ensureParentSupport(holder: { parentSupport?: unknown }): ParentSupport {
  const cur = holder.parentSupport;
  const receipts = isObj(cur) && Array.isArray(cur.receipts)
    ? cur.receipts.filter((r): r is SupportReceipt => isObj(r) && str(r.id, SUPPORT_RULES.idMax) && (r.status === 'claimed' || r.status === 'declined'))
    : [];
  const ps: ParentSupport = isObj(cur) && cur.version === 1 && Array.isArray(cur.receipts) && receipts.length === cur.receipts.length ? cur as ParentSupport : { version: 1, receipts };
  holder.parentSupport = ps;
  return ps;
}
export const hasReceipt = (ps: ParentSupport | undefined, id: string) => !!ps?.receipts.some(r => r.id === id);

// Weeks the coupon can still be accepted, counted on the issuer's calendar (0 = Sports Empire will expire it at its next week).
export const weeksLeft = (c: SupportCoupon, feed: SupportFeed) => Math.max(0, c.expiresWeek - feed.issuer.week);

// Why this coupon cannot be accepted ('' = it can). A facility coupon for a key the game does not have can only be declined.
export function claimBlock(c: SupportCoupon, ctx: ClubContext): '' | 'unknown-facility' {
  if (c.purpose !== 'facility') return '';
  return (ctx.facilityKeys ?? SUPPORT_RULES.facilityKeys).includes(c.facilityKey as string) ? '' : 'unknown-facility';
}

function matches(c: SupportCoupon, feed: SupportFeed, ctx: ClubContext) {
  return c.edition === ctx.edition && feed.edition === ctx.edition && c.id.startsWith(prefixOf(ctx.edition))
    && c.game === ctx.game && c.mode === ctx.mode && c.slot === ctx.slot && c.clubId === ctx.clubId;
}
// Coupons to show for the save that is open now: spec section 4 checks, plus not yet past expiry on the issuer's calendar.
export function visibleCoupons(feed: SupportFeed | null | undefined, ctx: ClubContext, ps?: ParentSupport): SupportCoupon[] {
  if (!feed || ctx.owned === false || feed.edition !== ctx.edition) return [];
  const seen = new Set<string>();
  return feed.coupons.filter(c => {
    if (seen.has(c.id)) return false; seen.add(c.id);
    return matches(c, feed, ctx) && !hasReceipt(ps, c.id) && feed.issuer.week < c.expiresWeek;
  });
}

// Sponsor deal: amount over `years` seasons, floor(amount/years) each, the remainder in the last season.
export function sponsorPayments(amount: number, years: number): number[] {
  if (!Number.isSafeInteger(amount) || amount < 0 || !Number.isInteger(years) || years < 1) throw new SupportError('invalid');
  const each = Math.floor(amount / years), out = Array.from({ length: years }, () => each);
  out[years - 1] += amount - each * years;
  return out;
}

const pushReceipt = (ps: ParentSupport, r: SupportReceipt) => { ps.receipts.push(r); if (ps.receipts.length > SUPPORT_RULES.keepReceipts) ps.receipts.splice(0, ps.receipts.length - SUPPORT_RULES.keepReceipts); };
function guard(ps: ParentSupport, c: SupportCoupon, ctx: ClubContext, feed?: SupportFeed) {
  if (!readCoupon(c) || c.edition !== ctx.edition || c.game !== ctx.game || c.mode !== ctx.mode || c.slot !== ctx.slot || c.clubId !== ctx.clubId || ctx.owned === false) throw new SupportError('invalid');
  if (feed && (feed.edition !== ctx.edition || feed.issuer.week >= c.expiresWeek)) throw new SupportError('not-claimable');
  if (hasReceipt(ps, c.id)) throw new SupportError('duplicate');
}

// Accept: records { id, status: 'claimed' } and returns what the game must add to its own books, in the same save.
//  capital  -> owner's equity: add amount to the club budget now
//  sponsor  -> group sponsor deal: payments[] per season (keep the remaining payments in the game's own structure)
//  facility -> money earmarked for the build budget of facilityKey
export function claimCoupon(ps: ParentSupport, c: SupportCoupon, ctx: ClubContext, o: { week?: number; feed?: SupportFeed } = {}): SupportEffect {
  guard(ps, c, ctx, o.feed);
  if (claimBlock(c, ctx)) throw new SupportError('unknown-facility');
  const effect: SupportEffect = c.purpose === 'sponsor' ? { kind: 'sponsor', amount: c.amount, currency: c.currency, years: c.years as number, payments: sponsorPayments(c.amount, c.years as number) }
    : c.purpose === 'facility' ? { kind: 'facility', amount: c.amount, currency: c.currency, facilityKey: c.facilityKey as string }
    : { kind: 'capital', amount: c.amount, currency: c.currency };
  pushReceipt(ps, { id: c.id, status: 'claimed', ...(o.week !== undefined ? { week: o.week } : {}), amount: c.amount, purpose: c.purpose });
  return effect;
}
// Decline: records { id, status: 'declined' }; Sports Empire refunds its reserve when it next reads this save.
export function declineCoupon(ps: ParentSupport, c: SupportCoupon, ctx: ClubContext, o: { week?: number } = {}): SupportReceipt {
  guard(ps, c, ctx);
  const r: SupportReceipt = { id: c.id, status: 'declined', ...(o.week !== undefined ? { week: o.week } : {}), amount: c.amount, purpose: c.purpose };
  pushReceipt(ps, r);
  return r;
}
