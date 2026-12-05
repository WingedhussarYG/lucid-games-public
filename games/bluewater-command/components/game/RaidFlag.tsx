'use client';
import {useLanguage} from '@/components/i18n/LanguageProvider';
import {translate} from '@/lib/i18n/translate';
import type {RaidBoss} from '@/lib/operations';

// A raid boss's own flag (e.g. the Kriegsmarine parody flag), sized like NationFlag.
export default function RaidFlag({boss}:{boss?:Pick<RaidBoss,'flag'>|null}) {
 const {locale}=useLanguage();
 if(!boss?.flag)return null;
 const label=translate('패러디 깃발',locale);
 return <img className="nation-flag raid-flag" src={boss.flag} alt={label} title={label} width={32} height={16}/>;
}
