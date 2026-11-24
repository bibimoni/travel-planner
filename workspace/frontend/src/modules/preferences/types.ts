/**
 * Travel preferences (UC-02). Option ids are stable keys shared with Gin;
 * labels live in ./constants.ts.
 */
export type Pace = 'packed' | 'relaxed' | 'moderate';
export type WalkingRange = 'over_5km' | 'under_1km' | 'about_3km';
export type SpendingLevel = 'saving' | 'moderate' | 'comfortable';

export type TravelPreferences = {
  foods: string[];
  avoid: string[];
  /** Places the user likes to visit. */
  places: string[];
  pace: Pace | null;
  walking: null | WalkingRange;
  spending: null | SpendingLevel;
};

export type PreferenceKey = keyof TravelPreferences;
