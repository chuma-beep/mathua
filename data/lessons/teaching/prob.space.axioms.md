# Probability Axioms

**Kolmogorov's axioms:** A probability on a sample space $\Omega$ is a function $P$ on the events of $\Omega$ with three properties: $P(A) \ge 0$ for every event, $P(\Omega) = 1$, and $P(\bigcup A_i) = \sum P(A_i)$ for any countable family of pairwise disjoint events.

## The three axioms

Nonnegativity says no event has a negative probability. Normalisation fixes the whole sample space at probability one. Countable additivity makes disjoint unions add, and it is the axiom that separates a genuine measure from a merely finitely additive set function. Every other rule of probability is a consequence of these three, which is why the axioms can be stated so briefly.

## Worked: the complement rule

The events $A$ and its complement are disjoint and their union is $\Omega$. Countable additivity applied to this two-event family gives $P(A) + P(\text{not } A) = P(\Omega)$, and normalisation turns the right side into one. Rearranging gives $P(\text{not } A) = 1 - P(A)$. The same argument with the empty event shows that $P(\emptyset)$ is zero, because $\Omega$ and the empty set partition $\Omega$.

## Consequences and independence

Monotonicity, the inclusion-exclusion identity and the union bound all follow from the axioms. Independence does not: it is an extra modelling assumption, the equation $P(A \cap B) = P(A)P(B)$ imposed on top of the measure. Keeping the two ideas separate matters because a probability can satisfy the axioms and still fail every independence claim a careless model makes.

## Theorem (the Kolmogorov axioms)

A probability measure on a sample space $\Omega$ with event class $\mathcal F$ is a function $P:\mathcal F\to[0,1]$ with $P(\Omega)=1$ and countable additivity: for disjoint $A_1,A_2,\dots$ in $\mathcal F$, $P(\bigcup_iA_i)=\sum_iP(A_i)$. From these three requirements follow $P(\varnothing)=0$, $P(A^c)=1-P(A)$ and monotonicity.

## Proof

Taking $A_1=\Omega$ and $A_i=\varnothing$ for $i\ge2$ in additivity gives $1=P(\Omega)+\sum_{i\ge2}P(\varnothing)$, so $P(\varnothing)=0$. For complements, $\Omega=A\cup A^c$ is a disjoint union, so $1=P(A)+P(A^c)$. If $A\subseteq B$ then $B=A\cup(B\setminus A)$ disjointly, so $P(B)=P(A)+P(B\setminus A)\ge P(A)$.

## Worked example

Roll a fair die, so $\Omega=\{1,\dots,6\}$ and $P(\{k\})=1/6$.

**Step 1.** $P(\text{even})=P(\{2,4,6\})=3/6=0.5$ by finite additivity.

**Step 2.** $P(\text{not }6)=1-P(\{6\})=5/6$ by the complement rule.

**Step 3.** $P(\{2\}\cup\{4\})=1/6+1/6=1/3$ since the events are disjoint.

**Answer.** $P(\text{even})=0.5$, $P(\text{not }6)=0.8333$, $P(\{2\}\cup\{4\})=0.3333$.

**Check.** The three values sum consistently: $P(\text{even})+P(\text{odd})=1$ and $P(\{2\}\cup\{4\})\le P(\text{even})$, as monotonicity requires.

### Common mistake

adding probabilities of overlapping events. For $\{2,4\}$ and $\{4,6\}$ the sum $1/3+1/3=2/3$ double counts the outcome 4, and the union has probability $5/6$ because it contains the five outcomes $2,4,5,6$ and the shared value 4 counts once.
