import { redirect } from 'next/navigation';
// The portal address is supplied by whoever hosts this copy; no address is built in.
const portal = (process.env.NEXT_PUBLIC_LUCID_PORTAL_URL || '/').replace(/#.*$/, '');
export default function Downloads() {
  redirect(portal + '#backup');
}
