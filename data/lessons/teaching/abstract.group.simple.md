# Simple Groups

**Simple group:** A nontrivial group $G$ is simple if its only normal subgroups are $\{e\}$ and $G$ itself. Simplicity is the group analogue of primality: the group cannot be split into a nontrivial normal subgroup and a quotient.

## No proper nontrivial normal subgroups

To prove a group is simple, show that any normal subgroup is trivial. To refute simplicity, one counterexample is enough: a normal subgroup strictly between $\{e\}$ and $G$. Abelian groups give the first family of examples, because every subgroup of an abelian group is normal.

## Worked: Z_7 is simple and Z_6 is not

1. The subgroups of $Z_7$ correspond to the divisors of 7: only 1 and 7. So $Z_7$ has no proper nontrivial subgroup, hence no proper nontrivial normal subgroup.
2. The divisors of 6 give the subgroup $\{0, 3\}$ of order 2 inside $Z_6$.
3. Because $Z_6$ is abelian, that subgroup is normal, so $Z_6$ is not simple.

In general a cyclic group is simple exactly when its order is prime.

## The smallest nonabelian simple group

The alternating group $A_5$, of order 60, is the smallest nonabelian simple group. Every smaller nonabelian group has a nontrivial proper normal subgroup. The simple groups therefore begin with the cyclic groups $Z_p$ of prime order and the alternating group $A_5$.

## Theorem (Simplicity of $A_n$)

For $n \ge 5$ the alternating group $A_n$ is simple.

## Proof

Take a nontrivial normal $N \trianglelefteq A_n$ and $e \ne \sigma \in N$. If $\sigma$ is not a 3-cycle, one shows that a conjugate of $\sigma$ fails to commute with $\sigma$, so the commutator is a nontrivial element of $N$ that moves fewer points; iterating reduces to the case where $N$ contains a 3-cycle. All 3-cycles are conjugate in $A_n$ for $n \ge 5$, so $N$ contains every 3-cycle, and 3-cycles generate $A_n$. Hence $N = A_n$.

## Worked example

Use simplicity of $A_5$ to show $S_5$ has no subgroup of order $60$ other than $A_5$.

**Step 1.** A subgroup of index $2$ is normal.

**Step 2.** The only normal subgroups of $S_5$ are $\{e\}$, $A_5$ and $S_5$ by simplicity of $A_5$.

**Step 3.** An index-$2$ subgroup has order $60$ and must be $A_5$.

**Answer.** $A_5$ is the unique subgroup of order $60$ in $S_5$.

**Check.** $|S_5| = 120$ and $|A_5| = 60 = 120/2$, so the index is $2$, consistent with $A_5 \trianglelefteq S_5$.

### Counterexample

Simplicity fails at $n = 4$, and the failure is visible. $A_4$ has order $12$ and contains the Klein four group $V = \{e, (12)(34), (13)(24), (14)(23)\}$ as a nontrivial proper normal subgroup, so $A_4$ is not simple. The proof above breaks at the conjugacy step: for $n = 4$ the 3-cycles split into two conjugacy classes, so containing one 3-cycle no longer forces containing all of them.
