# Study design

Study design determines what a data set can support. A well-designed experiment can support a causal claim. An observational study usually cannot.

## Experimental units and groups

The experimental units are the people, plants or objects that receive a treatment. A treatment group receives one condition. A control group receives a baseline or placebo condition.

If an experiment has $g$ groups with $n$ units in each, the total number of units is $gn$. Random assignment decides which unit enters which group.

Randomisation protects against systematic differences between the groups. Without it, a difference in the response may reflect a difference that existed before the treatment.

## Randomized blocks

A randomized block design first divides units into blocks that are similar. Each block then receives every treatment in random order.

With $t$ treatments and $b$ blocks, there are $tb$ treatment-block cells. Blocking reduces variability caused by the blocking variable, so the treatment comparison becomes more precise.

A matched-pairs design is the special case with two treatments and one pair per block.

## Proportional allocation

In a stratified sample, the population is divided into strata. Proportional allocation gives each stratum a share of the sample equal to its share of the population.

If one stratum is one quarter of the population and the sample has 80 units, that stratum receives $80/4=20$ units.

Report the design, the randomisation and the sample size. A number without its design is hard to interpret.

## Worked example

An experiment compares three treatments with eight units in each group. A second experiment uses a randomized block design with four treatments and five blocks. Compute the number of units in each, and state what random assignment buys that a comparison of volunteers does not.

1. The first design has \(3\times8=24\) units, eight per treatment.
2. The blocked design has \(4\times5=20\) treatment-block cells, one unit in each cell.
3. In the first design random assignment decides which eight units receive which treatment; in the second it decides the order of the four treatments within each block.
4. A comparison of volunteers confounds the treatment with whatever made a person volunteer, so a difference in response can reflect that prior difference rather than the treatment.

## Derivation

Let \(Y_i(1)\) and \(Y_i(0)\) be the potential responses of unit \(i\) under treatment and control, and let \(T_i\) record the assignment. Randomisation makes \(T_i\) independent of the pair \((Y_i(1),Y_i(0))\), so
\[
E[Y\mid T=1]-E[Y\mid T=0]=E[Y(1)]-E[Y(0)],
\]
which is the average treatment effect. Without independence the left side instead equals the effect plus the selection bias
\[
E[Y(0)\mid T=1]-E[Y(0)\mid T=0],
\]
the difference in what the two groups would have done without treatment. Blocking attacks variance rather than bias: if blocks explain a share \(\rho^2\) of the response variance, comparing treatments within blocks removes that share from the error, so the same number of units yields a narrower interval. Stratified sampling applies the same idea to estimation, giving each stratum a sample share equal to its population share so that the weighted average is unbiased for the population.

### Common mistake

Randomisation does not guarantee that the groups look alike in any one realised experiment; it guarantees that the assignment is independent of the potential outcomes in expectation. Checking baseline balance is still worth doing, but a chance imbalance is not evidence of a broken design.
