import {redirect} from 'next/navigation';
import {publicSavePage} from '@/lib/public-downloads';

export default function Downloads() {
  redirect(publicSavePage);
}
