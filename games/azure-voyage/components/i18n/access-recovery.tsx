'use client';
import {LanguageSelector} from './language-selector';
import {useUiLocale} from './locale-provider';

export function AccessRecovery({sandbox}:{sandbox:boolean}){
 const {t}=useUiLocale();
 return <main className="login-screen"><section>
  <LanguageSelector showNote/><span className="eyebrow">AZURE VOYAGE</span><h1>{t('청해의 항로')}</h1>
  <p role="alert">{t(sandbox?'샌드박스는 개발자 모드에서만 열 수 있습니다.':'지원하지 않는 플레이 모드입니다.')}</p>
  <p><a className="gold login-button" href="/?mode=player">{t('일반 플레이로 전환')}</a></p>
 </section></main>;
}
