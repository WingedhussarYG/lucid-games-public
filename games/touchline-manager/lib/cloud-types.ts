export type SaveSummary = {
  title: string; manager: string; teamId: string; teamName: string;
  leagueName: string; year: number; day: string; round: number;
  matchMinute: number | null;
  mode?: "manager" | "owner"; sandbox?: boolean; nationalName?: string | null; clubJob?: string | null;
  /** The club was created by the player in place of a stock club: its name is the player's own. */
  founded?: boolean;
};
export type CloudSlot = SaveSummary & {
  slot: number; revision: string; createdAt: string; savedAt: string;
};
export type SaveStatus = 'saved' | 'dirty' | 'saving' | 'error' | 'conflict';
