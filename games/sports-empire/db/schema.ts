import {sqliteTable,text,integer} from 'drizzle-orm/sqlite-core';
export const developerIdentity=sqliteTable('developer_identity',{roleKey:text('role_key').primaryKey(),userId:text('user_id').notNull()});
export const empireProfiles=sqliteTable('empire_profiles',{owner:text('owner').primaryKey(),revision:integer('revision').notNull(),state:text('state').notNull(),mutation:text('mutation').notNull().default(''),updatedAt:text('updated_at').notNull()});
export const empireOperations=sqliteTable('empire_operations',{id:text('id').primaryKey(),owner:text('owner').notNull(),game:text('game').notNull(),status:text('status').notNull(),request:text('request').notNull(),packet:text('packet').notNull(),result:text('result'),createdAt:text('created_at').notNull()});
