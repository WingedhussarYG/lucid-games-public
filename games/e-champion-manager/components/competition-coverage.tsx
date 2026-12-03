'use client';
import {COMPETITION_RULES,COMPETITION_AUDIT_DATE} from '@/lib/competition-rules';
import {localiseText} from './language-provider';

export function CompetitionCoverage(){
 return <section className="panel competition-coverage"><div className="panel-title"><h3>대회 반영 현황</h3><small>{COMPETITION_AUDIT_DATE}</small></div>
  <p>6개 지역 1군 구단의 아스트라 컨플릭트 대회와 국가대표 대회입니다. 참가팀은 커리어 성적으로 결정됩니다.</p>
  <div className="rules-grid">{Object.entries(COMPETITION_RULES).map(([id,r])=><article key={id}><h4>{localiseText(r.name)}</h4><small>{r.window}</small><p>{localiseText(r.detail)}</p></article>)}</div>
  <p>상금·훈련 효과는 게임 재정에 맞춰 적용합니다. GEC는 달러 상금을, 밸러 컵은 위안 상금에 고정 게임 환산율 0.14를 적용합니다. KEA 컵 상금과 부트캠프 성장 효과는 게임 설정입니다.</p>
  <p>기존 저장에서는 시작일이 지난 신규 대회를 다음 시즌부터 적용합니다. 미래 시즌은 2026 형식을 반복하는 가상 일정입니다.</p>
  <details><summary>별도 로스터가 필요한 대회</summary><p>2부·아카데미 대회와 여성부 대회는 별도 참가 자격과 로스터가 필요해 현재 1군 일정에 넣지 않았습니다. ERX 초청 챌린지는 전체 하부리그를 대체하지 않습니다. 다른 게임 종목의 대회도 포함하지 않습니다.</p></details>
 </section>;
}
