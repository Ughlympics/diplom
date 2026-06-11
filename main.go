package main

import (
	"DPos/experimental"
	"fmt"
)

func main() {
	fmt.Println("Hello, World!")
	//experimental.Step1()

	//stat := experimental.RunSimulation(2500, 50, 21, 2500, 50, 0.4, 0.2, 0.15, 0.15, 0.1, true, 1)
	//experimental.PrintMetrics(stat)

	onehundred := experimental.RunSimulation100Times(
		2500,
		50,
		51,
		2500,
		50,

		0.4,
		0.2,
		0.15,
		0.15,
		0.1,

		true,
		0,
	)

	experimental.PrintAveragedMetrics(onehundred)

	//first exp
	//experimental.RunExperiment1()

	// Part off 2 3

	//sybil
	//fmt.Println("Sybil attack")
	//for s := 0.05; s <= 0.6; s += 0.05 {
	//	result := experimental.RunCollusionExperiment(2500, 50, 21, 0.4, s)

	//	fmt.Println(result)
	//}

	//fmt.Println("Apathy attack")

	//for p := 1.0; p >= 0.1; p -= 0.1 {
	//	result := experimental.RunApathyExperiment(2500, 50, 21, 0.4, 0.15, p)

	//	fmt.Println(result)
	//}

	//fmt.Println("CSV1")
	//experimental.SaveExperiment1()

	//fmt.Println("CSV2")
	//experimental.SaveExperiment2()

	//fmt.Println("CSV3")
	//experimental.SaveExperiment3()

}
