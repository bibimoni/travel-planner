package model

import "time"

type FriendshipStatus string

const (
	FriendshipPending  FriendshipStatus = "pending"
	FriendshipAccepted FriendshipStatus = "accepted"
)

type FriendRelation string

const (
	FriendRelationNone     FriendRelation = "none"
	FriendRelationSent     FriendRelation = "request_sent"
	FriendRelationReceived FriendRelation = "request_received"
	FriendRelationFriend   FriendRelation = "friend"
)

type Friendship struct {
	RequesterID string
	AddresseeID string
	Status      FriendshipStatus
	RequestedAt time.Time
	AcceptedAt  *time.Time
}

type Friend struct {
	User  User
	Since time.Time
}

type FriendRequest struct {
	User        User
	RequestedAt time.Time
}

type FriendSearchResult struct {
	User     User
	Relation FriendRelation
}
