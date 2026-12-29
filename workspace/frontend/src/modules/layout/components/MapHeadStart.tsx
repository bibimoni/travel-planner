'use client';

import { useEffect } from 'react';

import { usePathname } from 'next/navigation';
import { useQueryClient } from '@tanstack/react-query';

import { preloadLeafletMap } from '@/shared/components/LazyLeafletMap';
import { prefetchMapPlaces } from '@/modules/assistant-mock/useMapPlaces';

/** Khám phá, a trip's Bản đồ tab and a plan: they always show the map. */
const MAP_PAGE = /^\/(explore\/?$|trips\/[^/]+\/(map|plans\/[^/]+)\/?$)/;

/**
 * RequireUser renders no page until the account is known. On a map page this
 * starts the map and its places meanwhile, instead of one after the other.
 */
export function MapHeadStart() {
  const client = useQueryClient();
  const onMapPage = MAP_PAGE.test(usePathname());

  useEffect(() => {
    if (!onMapPage) return;
    preloadLeafletMap();
    void prefetchMapPlaces(client);
  }, [client, onMapPage]);

  return null;
}
