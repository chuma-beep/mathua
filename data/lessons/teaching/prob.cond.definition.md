# Conditional Probability

**Conditional probability** is the chance of an event after the sample space has been restricted to another event.

## Conditioning on an event

For events $A$ and $B$ with $P(B)>0$, the conditional probability of $A$ given $B$ is
$$P(A \mid B) = \frac{P(A \cap B)}{P(B)}.$$
The denominator rescales the probability so that the outcomes outside $B$ no longer count. Conditioning is therefore not a new probability rule. It is the ordinary rule applied to the smaller sample space $B$.

## The conditional probability formula

A school has 40 students in the band, and 6 of them also play in the orchestra. If a band member is chosen at random, the chance that the student also plays in the orchestra is
$$P(\text{orchestra} \mid \text{band}) = \frac{6}{40} \Big/ \frac{40}{40} = \frac{6}{40} = 0.15.$$
The numerator counts the students in both groups. The denominator counts only the students in the conditioning group, so students outside the band never enter the calculation.

## Updating a sample space

A two-way table makes the restricted sample space visible. Put the conditioning event in one row or column, then divide the joint count by that row or column total. If 25 students play a sport, and 10 of those also play an instrument, then
$$P(\text{instrument} \mid \text{sport}) = \frac{10}{25} = 0.4.$$
The same table also gives $P(\text{sport} \mid \text{instrument})$ with a different denominator. Reversing the condition reverses which total is used, which is why $P(A \mid B)$ and $P(B \mid A)$ are usually different.

## Theorem (conditional probability)

For $P(B)>0$, $P(A\mid B)=P(A\cap B)/P(B)$. This is a probability measure on the events inside $B$, so it satisfies the same axioms with $B$ playing the role of the whole space.

## Proof

Define $Q(A)=P(A\cap B)/P(B)$ for events $A$. Then $Q\ge0$, $Q(\Omega)=P(B)/P(B)=1$, and for disjoint $A_i$, $Q(\bigcup_iA_i)=P(\bigcup_i(A_i\cap B))/P(B)=\sum_iP(A_i\cap B)/P(B)=\sum_iQ(A_i)$ by additivity of $P$ on the disjoint family $A_i\cap B$. Hence $Q$ is a probability measure.

## Worked example

Two fair dice are rolled. Find the probability that the total is 8 given that the first die shows 3.

**Step 1.** $B$ is first die 3, with $P(B)=1/6$.

**Step 2.** Total 8 with first die 3 forces the second to be 5: $P(A\cap B)$ is the probability of the single outcome $(3,5)$, namely $1/36$.

**Step 3.** $P(A\mid B)=(1/36)/(1/6)=1/6$.

**Answer.** $1/6$, the chance that the second die shows 5.

**Check.** Among the six equally likely outcomes with first die 3, exactly one gives total 8, so the conditional probability is $1/6$ directly.

### Common mistake

reversing the conditioning, computing $P(B\mid A)=1/5$ instead, since five outcomes give total 8 and only one has first die 3.
