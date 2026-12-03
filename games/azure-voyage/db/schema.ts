import { sqliteTable, text, integer, primaryKey, index } from 'drizzle-orm/sqlite-core';
export const saves=sqliteTable('saves',{userId:text('user_id').primaryKey(),state:text('state').notNull(),revision:integer('revision').notNull().default(0),updatedAt:text('updated_at').notNull()});
// Public geography only; no account, inventory, price or save data.
export const tradeRoutes=sqliteTable('trade_routes',{
 version:integer('version').notNull(),origin:integer('origin').notNull(),destination:integer('destination').notNull(),km:integer('km').notNull(),
},table=>[primaryKey({columns:[table.version,table.origin,table.destination]}),index('trade_routes_destination').on(table.version,table.destination)]);
