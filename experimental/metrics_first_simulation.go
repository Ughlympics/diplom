package experimental

import (
	"fmt"
)

func RunSimulation(
	N int,
	M int,
	K int,
	R int,
	E int,
	gamma float64,
	alpha float64,
	pOff float64,
	pInv float64,
	tau float64,
	useWhales bool,
	numofexp int,
) GlobalMetrics {
	influentialVotersSum := 0

	nodes := GenerateNodes(N, gamma)

	allBlocks := []Block{}
	totalSlots := 0

	captureCount := 0
	concentrationSum := 0.0
	epochs := 0

	roundsDone := 0

	for roundsDone < R {

		// 1. candidate selection (random or with whales)
		candidates := SelectCandidates(nodes, M)

		// 2. voting (with or without whales)
		if useWhales {
			candidates = VoteWhaleForOneCandidate_ver2(nodes, candidates, K)
		} else {
			VoteRandom(nodes, candidates)
		}

		// 3. obvious delegates
		delegates := SelectDelegates(candidates, K)

		//first exp conditions
		if numofexp == 1 {
			influential := CountInfluentialVoters(nodes, delegates)
			influentialVotersSum += influential
		}

		// 4. determining how many rounds to simulate in this epoch (E or remaining rounds)
		roundsLeft := R - roundsDone
		currentE := E
		if roundsLeft < E {
			currentE = roundsLeft
		}

		// 5. gen blocks
		blocks := GenerateBlocks(delegates, currentE, alpha, pOff, pInv, tau)

		allBlocks = append(allBlocks, blocks...)
		totalSlots += currentE

		// 6. local metrics for the current epoch
		epochMetrics := ComputeMetrics(blocks, currentE, delegates)

		if epochMetrics.Capture {
			captureCount++
		}

		concentrationSum += epochMetrics.Concentration
		epochs++

		roundsDone += currentE
	}

	// 7. gloval metrics for the whole simulation
	global := ComputeMetrics(allBlocks, totalSlots, []Delegate{})

	// 8. add capture and concentration to global metrics
	if epochs > 0 {
		global.Concentration = concentrationSum / float64(epochs)
		global.Capture = float64(captureCount)/float64(epochs) > 0.5
	}

	//fisrt exp cond
	if epochs > 0 && numofexp == 1 {
		global.InfluentialVoters =
			int(float64(influentialVotersSum) / float64(epochs))
	}

	return global
}

func PrintMetrics(m GlobalMetrics) {
	fmt.Println("===== Результати симуляції DPoS =====")

	fmt.Printf("Загальна кількість слотів: %d\n", m.TotalSlots)
	fmt.Printf("Створено блоків: %d\n", m.ProducedBlocks)

	fmt.Printf("Валідні блоки: %d\n", m.ValidBlocks)
	fmt.Printf("Невалідні блоки: %d\n", m.InvalidBlocks)

	fmt.Printf("Доступність мережі (Availability): %.2f%%\n", m.Availability*100)
	fmt.Printf("Частка невалідних блоків (Invalid Share): %.2f%%\n", m.InvalidShare*100)
	fmt.Printf("Частота форків (Fork Rate): %.2f%%\n", m.ForkRate*100)

	fmt.Printf("Середня затримка (Latency): %.2f слотів\n", m.Latency)

	if m.Capture {
		fmt.Println("⚠️ Мережа була захоплена (більшість делегатів зловмисні)")
	} else {
		fmt.Println("✅ Мережа не була захоплена")
	}

	fmt.Printf("Рівень централізації (Concentration): %.2f%%\n", m.Concentration*100)

	if m.InfluentialVoters > 0 {
		fmt.Printf(
			"Кількість впливових виборців: %d\n",
			m.InfluentialVoters,
		)
	}

	fmt.Println("=====================================")
}

// PREVIOUS VERSION (WITH CORRUPTION FILTER / WORST-CASE SCENARIO):
// The function artificially guaranteed that K unique attackers
// would be included in the candidate list (M), completely ignoring their actual network stake.
// This simulated a worst-case scenario (Sybil attack), where a cartel bypasses
// registration barriers and wins through perfect coordination in the election.
// its about  SelectCandidatesWithAttackers function.

// /sybil
func RunCollusionExperiment(
	N int,
	M int,
	K int,
	gamma float64,
	attackerShare float64,
) AttackMetrics {

	nodes := GenerateNodes(N, gamma)

	AssignAttackers(nodes, attackerShare)

	//place to switch to functions (SelectCandidatesFair or SelectCandidatesWithAttackers)
	candidates := SelectCandidatesFair(nodes, M, K)

	VoteCollusion(nodes, candidates)

	delegates := SelectDelegates(candidates, K)
	attackerDelegates := CountAttackerDelegates(delegates)

	ratio := float64(attackerDelegates) / float64(K)

	return AttackMetrics{
		AttackerShare: attackerShare,

		AttackerDelegates: attackerDelegates,

		BFTBroken: ratio >= 0.34,

		FullCapture: ratio >= 0.51,
	}
}

// Aphathy part
func RunApathyExperiment(
	N int,
	M int,
	K int,

	gamma float64,

	attackerShare float64,

	participationRate float64,
) ApathyMetrics {

	nodes := GenerateNodes(N, gamma)

	AssignAttackers(nodes, attackerShare)

	//place to switch to functions (SelectCandidatesFair or SelectCandidatesWithAttackers)
	candidates :=
		SelectCandidatesWithAttackers(
			nodes,
			M,
			K,
		)

	VoteWithApathy(
		nodes,
		candidates,
		participationRate,
	)

	delegates := SelectDelegates(candidates, K)
	attackerDelegates := CountAttackerDelegates(delegates)
	ratio := float64(attackerDelegates) / float64(K)

	return ApathyMetrics{
		ParticipationRate: participationRate,

		AttackerShare: attackerShare,

		AttackerDelegates: attackerDelegates,

		BFTBroken: ratio >= 0.34,

		FullCapture: ratio >= 0.51,
	}
}

/////////////////////////////////////////////////////////
////////////////
/////////////////////////////////////////////////////////
//RRRRRRRRROOOOOOOOAAAAAAARRRRRRR

// func RunSimulation(
// 	N int,
// 	M int,
// 	K int,
// 	R int,
// 	E int,
// 	gamma float64,
// 	alpha float64,
// 	pOff float64,
// 	pInv float64,
// 	tau float64,
// 	useWhales bool,
// ) GlobalMetrics {

// 	nodes := GenerateNodes(N, gamma)

// 	allBlocks := []Block{}

// 	roundsDone := 0

// 	for roundsDone < R {

// 		candidates := SelectCandidates(nodes, M)

// 		if useWhales {
// 			candidates = VoteWhaleForOneCandidate(nodes, candidates, K)
// 		} else {
// 			VoteRandom(nodes, candidates)
// 		}

// 		delegates := SelectDelegates(candidates, K)

// 		roundsLeft := R - roundsDone
// 		currentE := E
// 		if roundsLeft < E {
// 			currentE = roundsLeft
// 		}

// 		blocks := GenerateBlocks(delegates, currentE, alpha, pOff, pInv, tau)

// 		allBlocks = append(allBlocks, blocks...)

// 		roundsDone += currentE
// 	}

// 	return ComputeMetrics(allBlocks)
// }
