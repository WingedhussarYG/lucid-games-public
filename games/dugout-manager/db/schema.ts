// Intentionally empty by default.
// Add Drizzle tables here when the site actually needs a database.
// See examples/d1/db/schema.ts for an opt-in example.
import { sql } from 'drizzle-orm';
import { sqliteTable, text, integer, primaryKey, check } from 'drizzle-orm/sqlite-core';

export const careerSaves = sqliteTable('career_saves', {
  ownerId: text('owner_id').notNull(),
  slot: integer('slot').notNull(),
  revision: text('revision').notNull(),
  objectKey: text('object_key').notNull(),
  summary: text('summary').notNull(),
  matchJson: text('match_json'),
  createdAt: text('created_at').notNull(),
  updatedAt: text('updated_at').notNull(),
}, table => [
  primaryKey({ columns: [table.ownerId, table.slot] }),
  check('five_slots_only', sql`${table.slot} BETWEEN 1 AND 5`),
]);

export const developerIdentity = sqliteTable('developer_identity', {
  roleKey: text('role_key').primaryKey(),
  userId: text('user_id').notNull().unique(),
});

export const empireReceipts=sqliteTable('empire_receipts',{id:text('id').primaryKey(),owner:text('owner').notNull(),packet:text('packet').notNull()});

export const careerSimulations=sqliteTable('career_simulations',{ownerId:text('owner_id').notNull(),slot:integer('slot').notNull(),id:text('id').notNull(),revision:text('revision').notNull(),baseRevision:text('base_revision').notNull(),baseKey:text('base_key').notNull(),workKey:text('work_key').notNull(),meta:text('meta').notNull()},t=>[primaryKey({columns:[t.ownerId,t.slot]}),check('simulation_five_slots',sql`${t.slot} BETWEEN 1 AND 5`)]);
