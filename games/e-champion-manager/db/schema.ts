import {integer,sqliteTable,text,primaryKey} from 'drizzle-orm/sqlite-core';
export const careers=sqliteTable('careers',{userId:text('user_id').notNull(),slot:integer('slot').notNull(),name:text('name').notNull(),state:text('state').notNull(),mutation:text('mutation'),revision:integer('revision').notNull().default(1),updatedAt:text('updated_at').notNull()},t=>[primaryKey({columns:[t.userId,t.slot]})]);

export const empireReceipts=sqliteTable('empire_receipts',{userId:text('user_id').notNull(),operationId:text('operation_id').notNull(),packet:text('packet').notNull(),createdAt:text('created_at').notNull()},t=>[primaryKey({columns:[t.userId,t.operationId]})]);
export const developerIdentity=sqliteTable('developer_identity',{roleKey:text('role_key').primaryKey(),userId:text('user_id').notNull()});
