package experimental

import (
	"encoding/csv"
	"fmt"
	"os"
)

// Average scenario statistic collect
type AveragedSimulationMetrics struct {
	Availability  float64
	InvalidShare  float64
	ForkRate      float64
	Latency       float64
	Concentration float64

	AvgProducedBlocks float64
	AvgValidBlocks    float64
	AvgInvalidBlocks  float64

	CaptureProbability float64

	AvgInfluentialVoters float64
}

func RunSimulation100Times(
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
) AveragedSimulationMetrics {
	runs := 100

	var result AveragedSimulationMetrics

	for i := 0; i < runs; i++ {

		stat := RunSimulation(
			N,
			M,
			K,
			R,
			E,

			gamma,
			alpha,
			pOff,
			pInv,
			tau,

			useWhales,
			numofexp,
		)

		result.Availability += stat.Availability
		result.InvalidShare += stat.InvalidShare
		result.ForkRate += stat.ForkRate
		result.Latency += stat.Latency
		result.Concentration += stat.Concentration

		result.AvgProducedBlocks += float64(stat.ProducedBlocks)

		result.AvgValidBlocks += float64(stat.ValidBlocks)

		result.AvgInvalidBlocks += float64(stat.InvalidBlocks)

		result.AvgInfluentialVoters += float64(stat.InfluentialVoters)

		if stat.Capture {
			result.CaptureProbability += 1.0
		}
	}

	result.Availability /= float64(runs)
	result.InvalidShare /= float64(runs)
	result.ForkRate /= float64(runs)
	result.Latency /= float64(runs)
	result.Concentration /= float64(runs)

	result.AvgProducedBlocks /= float64(runs)
	result.AvgValidBlocks /= float64(runs)
	result.AvgInvalidBlocks /= float64(runs)

	result.AvgInfluentialVoters /= float64(runs)

	result.CaptureProbability /= float64(runs)

	return result
}

func PrintAveragedMetrics(
	m AveragedSimulationMetrics,
) {

	fmt.Println("===== Усереднені результати (100 запусків) =====")

	fmt.Printf(
		"Середня кількість створених блоків: %.2f\n",
		m.AvgProducedBlocks,
	)

	fmt.Printf(
		"Середня кількість валідних блоків: %.2f\n",
		m.AvgValidBlocks,
	)

	fmt.Printf(
		"Середня кількість невалідних блоків: %.2f\n",
		m.AvgInvalidBlocks,
	)

	fmt.Printf(
		"Availability: %.2f%%\n",
		m.Availability*100,
	)

	fmt.Printf(
		"Invalid Share: %.2f%%\n",
		m.InvalidShare*100,
	)

	fmt.Printf(
		"Fork Rate: %.2f%%\n",
		m.ForkRate*100,
	)

	fmt.Printf(
		"Latency: %.2f слотів\n",
		m.Latency,
	)

	fmt.Printf(
		"Concentration: %.2f%%\n",
		m.Concentration*100,
	)

	fmt.Printf(
		"Capture Probability: %.2f%%\n",
		m.CaptureProbability*100,
	)

	fmt.Printf(
		"Influential voters: %.2f\n",
		m.AvgInfluentialVoters,
	)

	fmt.Println("===============================================")
}

// First exp
type Experiment1Result struct {
	Gamma float64

	AvgInfluentialVoters float64
}

func RunExperiment1Point(gamma float64) Experiment1Result {
	runs := 100
	totalInfluential := 0

	for i := 0; i < runs; i++ {
		result := RunSimulation(
			2500,
			50,
			21,
			2500,
			50,

			gamma,

			0.2,
			0.15,
			0.15,
			0.1,

			true,

			1,
		)

		totalInfluential += result.InfluentialVoters
	}

	return Experiment1Result{
		Gamma: gamma,

		AvgInfluentialVoters: float64(totalInfluential) / float64(runs),
	}
}

func RunExperiment1() {
	results := []Experiment1Result{}

	for gamma := 0.2; gamma <= 0.9; gamma += 0.1 {

		r :=
			RunExperiment1Point(gamma)

		results = append(results, r)
	}

	SaveExperiment1(results)
}

func SaveExperiment1(results []Experiment1Result) {
	file, _ := os.Create("experiment1.csv")

	defer file.Close()

	writer := csv.NewWriter(file)

	defer writer.Flush()

	writer.Write([]string{
		"gamma",
		"avg_influential_voters",
	})

	for _, r := range results {

		writer.Write([]string{
			fmt.Sprintf("%.2f", r.Gamma),

			fmt.Sprintf(
				"%.2f",
				r.AvgInfluentialVoters,
			),
		})
	}
}

// Second exp
type AveragedAttackMetrics struct {
	AttackerShare float64

	AvgDelegates float64

	CaptureProbability float64
}

func Run100Experiments(attackerShare float64) AveragedAttackMetrics {
	totalDelegates := 0

	captureCount := 0

	runs := 100

	for i := 0; i < runs; i++ {

		result :=
			RunCollusionExperiment(
				2500,
				50,
				21,
				0.4,
				attackerShare,
			)

		totalDelegates += result.AttackerDelegates

		if result.FullCapture {
			captureCount++
		}
	}

	return AveragedAttackMetrics{
		AttackerShare: attackerShare,

		AvgDelegates: float64(totalDelegates) /
			float64(runs),

		CaptureProbability: float64(captureCount) /
			float64(runs),
	}
}

func SaveExperiment2() {

	results := []AveragedAttackMetrics{}

	for i := 1; i <= 12; i++ {

		s := float64(i) * 0.05

		r := Run100Experiments(s)

		results = append(results, r)
	}

	file, _ := os.Create("experiment2.csv")

	writer := csv.NewWriter(file)

	defer file.Close()

	writer.Write([]string{
		"attacker_share",
		"avg_delegates",
		"capture_probability",
	})

	for _, r := range results {

		writer.Write([]string{
			fmt.Sprintf("%.2f", r.AttackerShare),

			fmt.Sprintf("%.2f", r.AvgDelegates),

			fmt.Sprintf("%.4f", r.CaptureProbability),
		})
	}

	writer.Flush()
}

//Third exp

type AveragedApathyMetrics struct {
	ParticipationRate float64

	AvgAttackerDelegates float64

	CaptureProbability float64
}

func Run100ApathyExperiments(
	participationRate float64,
) AveragedApathyMetrics {

	runs := 100

	totalDelegates := 0

	captureCount := 0

	for i := 0; i < runs; i++ {
		result :=
			RunApathyExperiment(
				2500,
				50,
				21,

				0.4,

				0.15,

				participationRate,
			)

		totalDelegates +=
			result.AttackerDelegates

		if result.FullCapture {
			captureCount++
		}
	}

	return AveragedApathyMetrics{
		ParticipationRate: participationRate,

		AvgAttackerDelegates: float64(totalDelegates) /
			float64(runs),

		CaptureProbability: float64(captureCount) /
			float64(runs),
	}
}

func SaveExperiment3() {
	results := []AveragedApathyMetrics{}

	for p := 1.0; p >= 0.1; p -= 0.1 {
		r := Run100ApathyExperiments(p)

		results = append(results, r)
	}

	file, _ := os.Create("experiment3.csv")

	writer := csv.NewWriter(file)

	defer file.Close()

	writer.Write([]string{
		"participation_rate",
		"avg_attacker_delegates",
		"capture_probability",
	})

	for _, r := range results {

		writer.Write([]string{
			fmt.Sprintf("%.2f",
				r.ParticipationRate),

			fmt.Sprintf("%.2f",
				r.AvgAttackerDelegates),

			fmt.Sprintf("%.4f",
				r.CaptureProbability),
		})
	}

	writer.Flush()

}
