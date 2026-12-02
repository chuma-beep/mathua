# Pairwise and Mutual Independence

**Independence:** Events $A$ and $B$ are independent when $P(A \cap B) = P(A)P(B)$. A family is mutually independent when every subcollection satisfies the product rule.

## The product rule

Independence is a multiplicative condition, not the absence of a relationship in plain words. It says that learning one event occurred does not change the probability of the other. Two events with positive probability are independent exactly when $P(B \mid A) = P(B)$, which is the same equation written after dividing by $P(A)$.

## Worked: pairwise is not mutual

Throw two fair coins. Let $A$ be the first coin heads, $B$ the second heads, and $C$ the event that the two coins match. Each pair is independent, but the three are not mutually independent: once $A$ and $B$ are known, $C$ is determined, so $P(A \cap B \cap C) = 1/4$ while $P(A)P(B)P(C) = 1/8$. Pairwise independence is strictly weaker than mutual independence.

## Independence and disjointness

Two disjoint events with positive probability are dependent, because one occurring rules out the other. Independence and disjointness are easy to confuse and mean almost opposite things: disjoint events cannot both happen, while independent events carry no information about each other. A model that silently assumes one where it meant the other is wrong about the shape of its data.

## Theorem (pairwise independence is weaker than mutual independence)

Events are pairwise independent when $P(A_i\cap A_j)=P(A_i)P(A_j)$ for every pair, and mutually independent when every subcollection factorises. Mutual independence implies pairwise independence but not conversely.

## Proof

For a subcollection of size two, the factorisation over the whole subcollection is exactly the pairwise condition, so mutual independence implies pairwise. The converse fails by example: two independent fair coin flips $A,B$ and their sum modulo two $C$ have every pair independent but $P(A\cap B\cap C)=0$ against $P(A)P(B)P(C)=1/8$.

## Worked example

With $A$ first coin heads, $B$ second coin heads, $C$ the two coins differing, check the three pairs and the triple.

**Step 1.** $P(A\cap B)=1/4=P(A)P(B)$.

**Step 2.** $P(A\cap C)=1/4=P(A)P(C)$ and $P(B\cap C)=1/4$.

**Step 3.** $A\cap B\cap C$ is impossible, so $0\ne1/8$.

**Answer.** Pairwise independent but not mutually independent.

**Check.** $P(C)=1/2$ and $C$ is determined by $A$ and $B$, which is exactly why the triple factorisation fails while each pair works.

### Common mistake

inferring mutual independence from pairwise checks, which is the error the example exposes.
