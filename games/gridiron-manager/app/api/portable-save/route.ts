import {publicSavePage} from '@/lib/public-downloads';

export function GET() {
  return new Response(null, {status: 303, headers: {Location: publicSavePage, 'Cache-Control': 'no-store'}});
}
