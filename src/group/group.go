package group

type Group struct {
	id uint64
	leaderID uint64
	members map[uint64]bool
}

type Invitation struct {
	groupID uint64
}