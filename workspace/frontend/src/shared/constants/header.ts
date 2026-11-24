/**
 * Shared by server and client code, so it must not live in a 'use client'
 * module: a server component importing a plain value from one gets a client
 * reference instead of the object, and spreading it adds nothing.
 */
export type HeaderVariant = 'glass' | 'default';

/** Put this on the block the header should be "glass" over (e.g. the hero). */
export const GLASS_SECTION_ATTR = { 'data-header-variant': 'glass' } as const;

export const GLASS_SECTION_SELECTOR = '[data-header-variant="glass"]';
