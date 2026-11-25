import type { Declaration, ShareableField } from './types';

import { formatVnd, formatWeekdayDate } from '@/shared/lib/format';

import { WALKING_LABEL, constraintLabel } from './constants';

/** Human text of one declaration field, or null when it is empty. */
export const fieldValue = (
  d: Declaration,
  field: ShareableField
): null | string => {
  switch (field) {
    case 'freeDates':
      return d.freeDates.length
        ? d.freeDates.map(formatWeekdayDate).join(', ')
        : null;
    case 'budgetPerDay':
      return d.budgetPerDay ? `≤ ${formatVnd(d.budgetPerDay)}/ngày` : null;
    case 'walking':
      return d.walking
        ? `≤ ${WALKING_LABEL[d.walking].replace('+', '')}`
        : null;
    case 'constraints':
      return d.constraints.length
        ? d.constraints.map(constraintLabel).join(', ')
        : null;
    case 'places':
      return d.places.length
        ? d.places
            .map(
              p =>
                `${p.name} (${p.priority === 'required' ? 'Bắt buộc' : 'Ưu tiên'})`
            )
            .join(', ')
        : null;
  }
};
