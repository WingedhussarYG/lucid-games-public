import type {TeamDesign} from './team-design';
import type { Match, Tactics } from './game';

export type JobKind = 'club' | 'national';
export type OwnerStyle = 'property' | 'corporate' | 'royal' | 'empire' | 'consortium' | 'socios';
export type StaffRole = 'manager' | 'coach' | 'scout' | 'operations';
export type FacilityKind = 'stadium' | 'training' | 'academy' | 'medical' | 'scouting';
export type Staff = { id: string; name: string; role: StaffRole; rating: number; wage: number; fee: number; formation: string; philosophy: string };
export type ClubState = { tactics: Tactics; budget: number; balance: number; wageLimit: number; confidence: number };
export type JobOffer = { id: string; kind: JobKind; target: string; name: string; offered: string; expires: string; salary: number };
export type InternationalFixture = { competition?:string;phase?:string;decider?:'extra'|'penalties'|'seed'|'extra-seed';pens?:[number,number]; date?:string; delegated?:boolean; id: string; home: string; away: string; round: number; year: number; hg: number | null; ag: number | null };
export type NationalState = { country: string; squad: string[]; tactics: Tactics; fixtures: InternationalFixture[]; index: number; match: Match | null; confidence: number; results: { year: number; home: string; away: string; hg: number; ag: number }[] };
export type OwnerState = {
  style: OwnerStyle; wealth: number; reserve: number; invested: number; approval: number;
  staff: Staff[]; facilities: Record<FacilityKind, number>;
  projects: { kind: FacilityKind; finishRound: number; cost: number }[];
  priority: 'balanced' | 'youth' | 'immediate'; support: number; lastRecruitRound: number;
  log: { day: string; text: string }[];
};
export type Career = {
  version: 2; mode: 'manager' | 'owner'; sandbox: boolean;
  clubJob: string | null; nationalJob: string | null; national: NationalState | null;
  clubArchive: Record<string, ClubState>; offers: JobOffer[];
  jobHistory: { day: string; kind: JobKind; target: string; action: 'appointed' | 'resigned' | 'dismissed' }[];
  owner: OwnerState | null;
};
export type CareerSetup = { board?:import('./board-confidence').BoardDifficulty; founding?:TeamDesign; mode: 'manager' | 'owner'; job: 'club' | 'national' | 'dual'; nation: string; style: OwnerStyle; wealth: number; sandbox: boolean };
