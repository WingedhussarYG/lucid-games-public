CREATE TABLE `career_simulations` (
	`owner_id` text NOT NULL,
	`slot` integer NOT NULL,
	`id` text NOT NULL,
	`revision` text NOT NULL,
	`base_revision` text NOT NULL,
	`base_key` text NOT NULL,
	`work_key` text NOT NULL,
	`meta` text NOT NULL,
	PRIMARY KEY(`owner_id`, `slot`),
	CONSTRAINT "simulation_five_slots" CHECK("career_simulations"."slot" BETWEEN 1 AND 5)
);
