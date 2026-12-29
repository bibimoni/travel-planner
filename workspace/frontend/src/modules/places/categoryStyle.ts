import type { LucideIcon } from 'lucide-react';

import {
  MapPinIcon,
  PaletteIcon,
  LandmarkIcon,
  ScrollTextIcon,
  FerrisWheelIcon,
} from 'lucide-react';

type CategoryStyle = { color: string; Icon: LucideIcon };

const OTHER: CategoryStyle = { color: '#475569', Icon: MapPinIcon };

/** One colour and icon per kind of place, the same in the list and on the map. */
const STYLES: Record<string, CategoryStyle> = {
  art: { color: '#BE185D', Icon: PaletteIcon },
  culture: { color: '#0B72B9', Icon: LandmarkIcon },
  history: { color: '#B45309', Icon: ScrollTextIcon },
  leisure: { color: '#0F766E', Icon: FerrisWheelIcon },
};

export const categoryStyle = (category?: string) =>
  STYLES[category ?? ''] ?? OTHER;
