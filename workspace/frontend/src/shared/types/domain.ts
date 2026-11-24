/** Shapes shared by several modules. */

export type UserBrief = {
  id: string;
  fullName: string;
  avatarUrl?: null | string;
};

/** Roles inside one trip's group (CONTEXT.md: Khách du lịch / Phó nhóm / Trưởng nhóm). */
export type GroupRole = 'leader' | 'deputy' | 'member';

/** CONTEXT.md trip states. */
export type TripStatus = 'ended' | 'ongoing' | 'planning' | 'not_started';

export type DeclarationStatus = 'none' | 'draft' | 'confirmed';

/** ISO date "2026-11-01" (no time). */
export type IsoDate = string;
/** RFC3339 timestamp. */
export type IsoDateTime = string;
/** Integer amount in VND. */
export type Vnd = number;
