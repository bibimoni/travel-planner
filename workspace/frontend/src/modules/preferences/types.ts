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
  /** RFC3339, set by the server when the profile is saved (UC-02-0003). */
  updatedAt?: null | string;
  /** RFC3339, `preference_profiles.responded_at`: set on the first save, even if every question was skipped (UC-02-0001). */
  respondedAt?: null | string;
  walking: null | WalkingRange;
  spending: null | SpendingLevel;
};

export type PreferenceKey = keyof TravelPreferences;
