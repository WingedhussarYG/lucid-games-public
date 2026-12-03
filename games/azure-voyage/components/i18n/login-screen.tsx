'use client';
import {LanguageSelector} from './language-selector';
import {useUiLocale} from './locale-provider';
// Shown only when the local runtime did not supply a player (e.g. an unsupported host).
export function LoginScreen({retryPath}:{retryPath:string}){
 const {t}=useUiLocale();
 return <main className="login-screen"><section><LanguageSelector showNote/><span className="eyebrow">AZURE VOYAGE</span><h1>{t('청해의 항로')}</h1><p>{t('플레이어 정보를 확인하지 못했습니다. 다시 연결해 저장된 항해를 이어가세요.')}</p><a className="gold login-button" href={retryPath} target="_top">{t('다시 연결')}</a></section></main>;
}
