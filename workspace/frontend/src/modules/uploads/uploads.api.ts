import { api } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';

/** Multipart upload to Gin; the server stores the file and returns its public URL. */
export const uploadsApi = {
  image: (file: File, purpose: 'trip_cover' | 'place_proposal') => {
    const form = new FormData();
    form.append('file', file);
    form.append('purpose', purpose);
    // The client defaults to application/json, which makes axios turn FormData
    // into JSON. Saying multipart keeps it as FormData; axios then drops the
    // header so the browser adds the boundary itself.
    return api.post<{ url: string }>(ENDPOINTS.UPLOADS.IMAGE, form, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
  },
};
