'use client';

import type { TravelPreferences } from '@/modules/preferences/types';

import { useState, useContext, createContext } from 'react';

import { EMPTY_PREFERENCES } from '@/modules/preferences/constants';
import { usePreferences } from '@/modules/preferences/services/preferences.query';

const STORAGE_KEY = 'harmotrek.onboardingDraft';

type OnboardingState = {
  clearDraft: () => void;
  draft: TravelPreferences;
  setDraft: (next: TravelPreferences) => void;
};

const OnboardingContext = createContext<null | OnboardingState>(null);

const readStored = (): null | TravelPreferences => {
  if (typeof window === 'undefined') return null;
  try {
    return JSON.parse(sessionStorage.getItem(STORAGE_KEY) ?? 'null');
  } catch {
    return null;
  }
};

/**
 * Answers of the first-time preference questions (UC-02-0001), kept across
 * the /onboarding/* pages and a reload until they are saved on the review step.
 * Starts from what the user already saved, if anything.
 */
export function OnboardingProvider({
  children,
}: {
  children: React.ReactNode;
}) {
  const saved = usePreferences();
  // What the user changed in this session; until then, show what is saved.
  const [edited, setEdited] = useState<null | TravelPreferences>(readStored);

  const draft = edited ?? saved.data ?? EMPTY_PREFERENCES;

  const setDraft = (next: TravelPreferences) => {
    setEdited(next);
    sessionStorage.setItem(STORAGE_KEY, JSON.stringify(next));
  };

  const clearDraft = () => {
    setEdited(null);
    sessionStorage.removeItem(STORAGE_KEY);
  };

  return (
    <OnboardingContext.Provider value={{ draft, setDraft, clearDraft }}>
      {children}
    </OnboardingContext.Provider>
  );
}

export const useOnboarding = () => {
  const ctx = useContext(OnboardingContext);
  if (!ctx)
    throw new Error('useOnboarding must be used inside OnboardingProvider');
  return ctx;
};
