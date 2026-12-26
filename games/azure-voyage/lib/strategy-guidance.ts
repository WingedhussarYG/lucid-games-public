import {colonyCost} from './strategy-costs.ts';
import {canRule,type GrandStrategy} from './grand-strategy-state.ts';

type Colony = GrandStrategy['colonies'][number];
type Role = GrandStrategy['commission']['role'];
type Relation = GrandStrategy['relations'][number];

export function strategyChoices(g: GrandStrategy, visited: number[], draftNation: string, draftPort: number, partner: string) {
  const own = g.commission.nation;
  const seen = new Set(visited);
  const visitedPorts = Object.values(g.territories).filter(t => seen.has(t.port));
  const overseas = visitedPorts.filter(t => t.owner !== own);
  const governorPorts = g.colonies.filter(c => c.nation === draftNation && c.stage >= 3)
    .map(c => g.territories[c.port]).filter(Boolean);
  const governorPort = governorPorts.find(t => t.port === draftPort) ?? governorPorts[0];
  const others = g.nations.filter(n => n.id !== own);
  const counterpart = others.find(n => n.id === partner) ??
    others.find(n => n.id === overseas[0]?.owner) ?? others[0];
  return {visitedPorts, overseas, governorPorts, governorPort, others, counterpart};
}

export function colonyStep(c: Colony | undefined, relation: Relation | undefined) {
  if (!c) return {cost:0, issue:''} as const;
  const cost = colonyCost(c.stage);
  const issue = c.stage >= 4 ? 'maximum' :
    c.stage >= 1 && (!relation || relation.value < 20 || relation.treaty === 'none') ? 'access' :
    c.stage === 3 && !c.governor ? 'governor' :
    c.stage === 3 && c.supplies < 30 ? 'supplies' :
    c.stage === 3 && c.unrest >= 30 ? 'unrest' : '';
  return {cost,issue} as const;
}

export function independenceIssue(c: Colony, role: Role, relation: Relation | undefined, month: number, established: boolean) {
  if (established) return 'established';
  if (c.stage !== 4) return 'autonomy';
  if (!c.governor || (role !== 'governor' && role !== 'minister')) return 'governor';
  if (c.supplies < 50) return 'supplies';
  if (c.unrest >= 20) return 'unrest';
  if (c.leaseUntil <= month) return 'renew';
  if (!relation || relation.value < 60 || relation.treaty !== 'alliance') return 'alliance';
  return '';
}

// What stays behind when the player leaves the current nation. Same rules as the monthly settlement.
export function leavingSummary(g: GrandStrategy) {
  const own = g.commission.nation;
  return {
    missions: g.missions.filter(m => m.nation === own && !m.claimed && m.expires > g.month).length +
      (g.warMissions ?? []).filter(m => m.nation === own && !m.claimed && m.expires > g.month).length,
    leases: g.colonies.filter(c => c.nation === own).map(c => ({port:c.port, months:Math.max(0, c.leaseUntil - g.month)})),
    opponents: g.wars.filter(w => w.a === own || w.b === own).map(w => w.a === own ? w.b : w.a)
  };
}

// The one office to return to, judged against today's nations, authority and posts.
export function previousOffice(g: GrandStrategy) {
  const last = g.previous;
  if (!last) return null;
  const posts = g.colonies.filter(c => c.nation === last.nation && c.stage >= 3).map(c => c.port);
  const issue = !g.nations.some(n => n.id === last.nation) || (last.role === 'sovereign' && !canRule(g, last.nation)) ? 'authority' :
    last.role !== 'governor' || (last.port !== null && posts.includes(last.port)) ? '' :
    posts.length ? 'choose' : 'post';
  return {...last, issue} as const;
}

export function strategyBusyReason(raid:boolean, siege:boolean, pending:boolean, ready:boolean, saving:boolean) {
  if (raid) return 'raid';
  if (siege) return 'siege';
  if (pending) return 'pending';
  if (!ready) return 'connecting';
  return saving ? 'saving' : '';
}
