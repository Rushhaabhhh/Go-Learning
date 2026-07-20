package distsys

import "fmt"

type RaftRole int

const (
	RoleFollower RaftRole = iota
	RoleCandidate
	RoleLeader
)

// RaftNode models Raft's election safety & term-monotonicity state machine.
type RaftNode struct {
	ID          string
	CurrentTerm int
	VotedFor    string
	Role        RaftRole
	LeaderID    string
	VotesEarned int
}

type RequestVoteArgs struct {
	Term        int
	CandidateID string
}

type RequestVoteReply struct {
	Term        int
	VoteGranted bool
}

type AppendEntriesArgs struct {
	Term     int
	LeaderID string
}

type AppendEntriesReply struct {
	Term    int
	Success bool
}

func NewRaftNode(id string) *RaftNode {
	return &RaftNode{ID: id, Role: RoleFollower}
}

// HandleRequestVote enforces Raft's one-vote-per-term and term-monotonicity rules.
func (n *RaftNode) HandleRequestVote(args RequestVoteArgs) RequestVoteReply {
	if args.Term < n.CurrentTerm {
		return RequestVoteReply{Term: n.CurrentTerm, VoteGranted: false}
	}
	if args.Term > n.CurrentTerm {
		n.CurrentTerm = args.Term
		n.Role = RoleFollower
		n.VotedFor = ""
		n.LeaderID = ""
	}
	if n.VotedFor == "" || n.VotedFor == args.CandidateID {
		n.VotedFor = args.CandidateID
		return RequestVoteReply{Term: n.CurrentTerm, VoteGranted: true}
	}
	return RequestVoteReply{Term: n.CurrentTerm, VoteGranted: false}
}

// HandleHeartbeat processes a Leader AppendEntries heartbeat, stepping down any
// stale leader or candidate whose term is <= args.Term.
func (n *RaftNode) HandleHeartbeat(args AppendEntriesArgs) AppendEntriesReply {
	if args.Term < n.CurrentTerm {
		return AppendEntriesReply{Term: n.CurrentTerm, Success: false}
	}
	if args.Term > n.CurrentTerm || n.Role != RoleFollower {
		n.CurrentTerm = args.Term
		n.Role = RoleFollower
		n.VotedFor = ""
	}
	n.LeaderID = args.LeaderID
	return AppendEntriesReply{Term: n.CurrentTerm, Success: true}
}

// RaftCluster simulates an in-memory cluster with optional network partitions
// (`isolated[nodeID] = true`) to test quorum elections and stale-leader step-down.
type RaftCluster struct {
	Nodes    map[string]*RaftNode
	Order    []string
	Isolated map[string]bool
}

func NewRaftCluster(ids ...string) *RaftCluster {
	nodes := make(map[string]*RaftNode, len(ids))
	for _, id := range ids {
		nodes[id] = NewRaftNode(id)
	}
	return &RaftCluster{
		Nodes:    nodes,
		Order:    ids,
		Isolated: make(map[string]bool),
	}
}

func (c *RaftCluster) Quorum() int {
	return len(c.Nodes)/2 + 1
}

// StartElection transitions `candidateID` to Candidate, increments its term,
// requests votes from all non-isolated peers, and promotes it to Leader iff it reaches Quorum().
func (c *RaftCluster) StartElection(candidateID string) (bool, error) {
	cand, ok := c.Nodes[candidateID]
	if !ok {
		return false, fmt.Errorf("unknown node %q", candidateID)
	}
	cand.CurrentTerm++
	cand.Role = RoleCandidate
	cand.VotedFor = cand.ID
	cand.LeaderID = ""
	cand.VotesEarned = 1

	for _, peerID := range c.Order {
		if peerID == candidateID {
			continue
		}
		if c.Isolated[candidateID] || c.Isolated[peerID] {
			continue
		}
		peer := c.Nodes[peerID]
		reply := peer.HandleRequestVote(RequestVoteArgs{
			Term:        cand.CurrentTerm,
			CandidateID: cand.ID,
		})
		if reply.Term > cand.CurrentTerm {
			cand.CurrentTerm = reply.Term
			cand.Role = RoleFollower
			cand.VotedFor = ""
			return false, nil
		}
		if reply.VoteGranted {
			cand.VotesEarned++
		}
	}

	if cand.VotesEarned >= c.Quorum() {
		cand.Role = RoleLeader
		cand.LeaderID = cand.ID
		c.BroadcastHeartbeat(cand.ID)
		return true, nil
	}
	return false, nil
}

// BroadcastHeartbeat sends AppendEntries from leaderID to all reachable peers.
func (c *RaftCluster) BroadcastHeartbeat(leaderID string) {
	leader := c.Nodes[leaderID]
	if leader == nil || leader.Role != RoleLeader {
		return
	}
	for _, peerID := range c.Order {
		if peerID == leaderID || c.Isolated[leaderID] || c.Isolated[peerID] {
			continue
		}
		reply := c.Nodes[peerID].HandleHeartbeat(AppendEntriesArgs{
			Term:     leader.CurrentTerm,
			LeaderID: leader.ID,
		})
		if reply.Term > leader.CurrentTerm {
			leader.CurrentTerm = reply.Term
			leader.Role = RoleFollower
			leader.VotedFor = ""
			return
		}
	}
}
