package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// RoomReconciler is the operator's repair of every hội thoại; no API route reaches it.
type RoomReconciler struct {
	trips   service.TripService
	members service.MemberService
	chat    service.ChatService
}

func NewRoomReconciler(trips service.TripService, members service.MemberService, chat service.ChatService) *RoomReconciler {
	return &RoomReconciler{trips: trips, members: members, chat: chat}
}

// ReconcileAll makes every hội thoại match its nhóm. It returns how many chuyến đi it checked and
// joins the failures, each naming its trip.
func (r *RoomReconciler) ReconcileAll(ctx context.Context) (int, error) {
	ids, err := r.trips.IDs(ctx)
	if err != nil {
		return 0, err
	}
	var failures []error
	for _, id := range ids {
		if err := r.reconcile(ctx, id); err != nil {
			failures = append(failures, fmt.Errorf("trip %s: %w", id, err))
		}
	}
	return len(ids), errors.Join(failures...)
}

// shortcut: a change made while this one room is being repaired can be undone, except a removal; rerun the
// command, or lock the nhóm if it ever runs on a schedule.
func (r *RoomReconciler) reconcile(ctx context.Context, tripID string) error {
	trip, err := r.trips.Get(ctx, tripID)
	if err != nil {
		return err
	}
	members, err := r.members.List(ctx, trip.GroupID)
	if err != nil {
		return err
	}
	// The last member cannot leave, so an empty nhóm means bad data and must not empty the room.
	if len(members) == 0 {
		return errors.New("group has no active members, room left as it is")
	}
	people := make([]service.ChatMember, 0, len(members))
	for _, member := range members {
		people = append(people, service.ChatMember{UserID: member.UserID, DisplayName: member.DisplayName})
	}
	errs := []error{r.chat.ReconcileRoom(ctx, chatRoom(trip), people)}
	for _, member := range members {
		_, err := leaveIfRemoved(ctx, r.members, r.chat, trip, member.UserID)
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
