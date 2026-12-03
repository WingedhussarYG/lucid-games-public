CREATE TABLE `career_saves` (
	`owner_id` text NOT NULL,
	`slot` integer NOT NULL,
	`revision` text NOT NULL,
	`object_key` text NOT NULL,
	`summary` text NOT NULL,
	`created_at` text NOT NULL,
	`updated_at` text NOT NULL,
	PRIMARY KEY(`owner_id`, `slot`),
	CONSTRAINT "five_slots_only" CHECK("career_saves"."slot" BETWEEN 1 AND 5)
);
