'use client';

import type { Room, MatrixClient } from 'matrix-js-sdk';

import { useState, useEffect, useReducer } from 'react';

import {
  Direction,
  RoomEvent,
  SyncState,
  ClientEvent,
  MatrixEventEvent,
} from 'matrix-js-sdk';

const PAGE_SIZE = 30;

export function useMatrixTimeline(
  client: null | MatrixClient,
  roomId?: string
) {
  const [, update] = useReducer((version: number) => version + 1, 0);
  const [loadingOlder, setLoadingOlder] = useState(false);
  const [loadError, setLoadError] = useState('');
  useEffect(() => {
    if (!client || !roomId) return;
    const onRoomChange = (
      event: { getRoomId: () => string | undefined },
      room?: Room
    ) => {
      if ((room?.roomId ?? event.getRoomId()) === roomId) update();
    };
    const onReset = (room?: Room) => {
      if (room?.roomId === roomId) update();
    };
    client.on(ClientEvent.Sync, update);
    client.on(RoomEvent.Timeline, onRoomChange);
    client.on(RoomEvent.TimelineReset, onReset);
    client.on(RoomEvent.Redaction, onRoomChange);
    client.on(RoomEvent.LocalEchoUpdated, onRoomChange);
    client.on(MatrixEventEvent.Replaced, onRoomChange);
    update();
    return () => {
      client.off(ClientEvent.Sync, update);
      client.off(RoomEvent.Timeline, onRoomChange);
      client.off(RoomEvent.TimelineReset, onReset);
      client.off(RoomEvent.Redaction, onRoomChange);
      client.off(RoomEvent.LocalEchoUpdated, onRoomChange);
      client.off(MatrixEventEvent.Replaced, onRoomChange);
    };
  }, [client, roomId]);

  const room = client?.getRoom(roomId);
  const timeline = room?.getLiveTimeline();
  const loadOlder = async () => {
    if (!room || !client || loadingOlder) return;
    setLoadingOlder(true);
    setLoadError('');
    try {
      await client.scrollback(room, PAGE_SIZE);
      update();
    } catch {
      setLoadError('Chưa tải được tin nhắn cũ.');
    } finally {
      setLoadingOlder(false);
    }
  };
  return {
    loadOlder,
    loadError,
    loadingOlder,
    events: timeline?.getEvents(),
    isError: client?.getSyncState() === SyncState.Error,
    // Matrix hands out a token even when the room's first event is loaded.
    canLoadOlder:
      Boolean(timeline?.getPaginationToken(Direction.Backward)) &&
      !timeline?.getEvents().some(e => e.getType() === 'm.room.create'),
  };
}
