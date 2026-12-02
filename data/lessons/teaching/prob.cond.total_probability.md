# The Law of Total Probability

**Law of total probability:** If the events $B_1, \dots, B_n$ partition the sample space, then $P(A) = \sum P(A \mid B_i) P(B_i)$.

## Partitioning the sample space

A partition is a family of disjoint events whose union is the whole space, so every outcome lies in exactly one part. The event $A$ is then the disjoint union of its pieces $A \cap B_i$, and countable additivity makes the pieces add. Writing each piece as $P(A \mid B_i)P(B_i)$ turns that sum into a weighted average of the conditional probabilities, with the prior probabilities as the weights.

## Worked: two boxes

Two boxes are equally likely. Box one yields the event with probability three quarters and box two with probability one quarter. The two priors are one half each, so the total probability is $(1/2)(3/4) + (1/2)(1/4) = 0.5$. The answer is exactly between the two conditional chances because the boxes are equally likely, and unequal priors would pull it toward the more likely box.

## The denominator of Bayes

The quantity $\sum P(E \mid H_i)P(H_i)$ is the denominator of Bayes' theorem, so the law of total probability is what makes the posterior over a partition sum to one. Computing the unconditional probability of the evidence first, then dividing each weighted likelihood by it, is the standard two-step route from priors to posteriors.

## Theorem (the law of total probability)

If $B_1,\dots,B_n$ partition $\Omega$ with $P(B_i)>0$, then $P(A)=\sum_iP(A\mid B_i)P(B_i)$. Combined with the definition of conditional probability it gives Bayes' rule $P(B_j\mid A)=P(A\mid B_j)P(B_j)/\sum_iP(A\mid B_i)P(B_i)$.

## Proof

The sets $A\cap B_i$ are disjoint and their union is $A$, so additivity gives $P(A)=\sum_iP(A\cap B_i)$, and each term equals $P(A\mid B_i)P(B_i)$ by the multiplication rule. Bayes' rule divides the two expressions for $P(A\cap B_j)/P(A)$.

## Worked example

Machine 1 makes 60% of the output with a 2% defect rate, machine 2 makes 40% with a 5% rate. A defective item is found; which machine made it?

**Step 1.** $P(D)=0.6\cdot0.02+0.4\cdot0.05=0.012+0.02=0.032$.

**Step 2.** $P(M_1\mid D)=0.012/0.032=0.375$.

**Step 3.** $P(M_2\mid D)=0.02/0.032=0.625$.

**Answer.** $P(D)=0.032$, with posterior probabilities $0.375$ and $0.625$.

**Check.** The posteriors sum to 1, and machine 2, despite the smaller share of output, makes most of the defects because its rate is $2.5$ times higher.

### Common mistake

ignoring the base rate and answering $P(D\mid M_1)=0.02$ when the question asks for $P(M_1\mid D)$.
