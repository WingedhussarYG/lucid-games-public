export const dynamic = 'force-dynamic';
// The portal address is supplied by whoever hosts this copy; no address is built in.
const portal = (process.env.NEXT_PUBLIC_LUCID_PORTAL_URL || '/').replace(/#.*$/, '');
export function GET() {
  return new Response(null, { status: 303, headers: {
    Location: portal + '#backup',
    'Cache-Control': 'private, no-store',
    'Referrer-Policy': 'no-referrer'
  } });
}
