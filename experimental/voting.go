package experimental

import (
	"math/rand"
)

func VoteRandom(nodes []Node, candidates []Candidate) {
	for i := range candidates {
		candidates[i].Votes = 0
	}

	for _, n := range nodes {
		choice := rand.Intn(len(candidates))
		candidates[choice].Votes += n.Stake
	}
}

func VoteWhaleForOneCandidate(
	nodes []Node,
	candidates []Candidate,
	K int) []Candidate {
	for i := range nodes {
		nodes[i].VotedFor = -1
	}

	for i := range candidates {
		candidates[i].Votes = 0
	}

	whales := []Node{}
	others := []Node{}

	for i := range nodes {
		if nodes[i].IsWhale {
			whales = append(whales, nodes[i])
		} else {
			others = append(others, nodes[i])
		}
	}

	// Each whale votes for a random candidate
	targetCount := K
	if len(whales) < K {
		targetCount = len(whales)
	}

	// Randomly select targetCount candidates for whales to vote for
	perm := rand.Perm(len(candidates))
	whaleChoices := perm[:targetCount]

	// Each whale votes for their chosen candidate
	for i := range whales {
		candidateIndex := whaleChoices[i%targetCount]

		whales[i].VotedFor = candidateIndex
		candidates[candidateIndex].Votes += whales[i].Stake
	}
	//Others vote randomly
	for i := range others {
		choice := rand.Intn(len(candidates))

		others[i].VotedFor = choice
		candidates[choice].Votes += others[i].Stake
	}

	return candidates
}

func VoteWhaleForOneCandidate_ver2(
	nodes []Node,
	candidates []Candidate,
	K int,
) []Candidate {

	for i := range nodes {
		nodes[i].VotedFor = -1
	}

	for i := range candidates {
		candidates[i].Votes = 0
	}

	// move count of votes
	whaleCount := 0
	for _, n := range nodes {
		if n.IsWhale {
			whaleCount++
		}
	}

	// how many candidates support by whales
	targetCount := K
	if whaleCount < K {
		targetCount = whaleCount
	}

	// random candidates for whales
	perm := rand.Perm(len(candidates))
	whaleChoices := perm[:targetCount]

	whaleIndex := 0

	// voting
	for i := range nodes {

		// whsles
		if nodes[i].IsWhale {

			candidateIndex := whaleChoices[whaleIndex%targetCount]

			nodes[i].VotedFor = candidates[candidateIndex].ID

			candidates[candidateIndex].Votes += nodes[i].Stake

			whaleIndex++
		} else {

			// common nodes
			choice := rand.Intn(len(candidates))

			nodes[i].VotedFor = candidates[choice].ID

			candidates[choice].Votes += nodes[i].Stake
		}
	}

	return candidates
}

///////////////////////////////////////////
//First experiment
//////////////////////////////////////////

type GovernanceMetrics struct {
	InfluentialVoters int
}

func CountInfluentialVoters(
	nodes []Node,
	delegates []Delegate,
) int {

	delegateMap := make(map[int]bool)

	//id of choosen candidates
	for _, d := range delegates {
		delegateMap[d.ID] = true
	}

	voters := make(map[int]bool)

	//who voted for them
	for _, n := range nodes {

		if delegateMap[n.VotedFor] {
			voters[n.ID] = true
		}
	}

	return len(voters)
}

//////////////////////////////
///for sybil attack
/////////////////////////////

func VoteCollusion(
	nodes []Node,
	candidates []Candidate,
) {

	for i := range candidates {
		candidates[i].Votes = 0
	}

	attackerCandidates := []int{}

	for i, c := range candidates {
		if c.IsAttacker {
			attackerCandidates = append(attackerCandidates, i)
		}
	}

	for i := range nodes {
		// attacker voting
		if nodes[i].IsAttacker && len(attackerCandidates) > 0 {
			//cartel votes only for its own
			choice := attackerCandidates[rand.Intn(len(attackerCandidates))]
			nodes[i].VotedFor = candidates[choice].ID
			candidates[choice].Votes += nodes[i].Stake

		} else {
			// honest voting
			choice := rand.Intn(len(candidates))
			nodes[i].VotedFor = candidates[choice].ID
			candidates[choice].Votes += nodes[i].Stake
		}
	}
}

///////////////////////////////
// apathy of voters
//////////////////////////////

func VoteWithApathy(
	nodes []Node,
	candidates []Candidate,
	participationRate float64,
) {

	for i := range candidates {
		candidates[i].Votes = 0
	}

	attackerCandidates := []int{}

	for i, c := range candidates {

		if c.IsAttacker {
			attackerCandidates =
				append(attackerCandidates, i)
		}
	}

	for i := range nodes {

		// attackers always vote
		if nodes[i].IsAttacker {

			choice := attackerCandidates[rand.Intn(len(attackerCandidates))]

			nodes[i].VotedFor =
				candidates[choice].ID

			candidates[choice].Votes +=
				nodes[i].Stake

			continue
		}

		// honest participation probability
		if rand.Float64() > participationRate {
			continue
		}

		// honest random vote
		choice := rand.Intn(len(candidates))

		nodes[i].VotedFor =
			candidates[choice].ID

		candidates[choice].Votes +=
			nodes[i].Stake
	}
}
