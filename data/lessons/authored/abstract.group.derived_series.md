# The derived series

The derived series iterates the commutator subgroup. A group is solvable exactly when the series reaches the trivial subgroup in finitely many steps.

## Construction

Set \(G^{(0)}=G\) and \(G^{(k+1)}=[G^{(k)},G^{(k)}]\). Each term is normal in the previous one.

## Solvability

The series reaches the trivial subgroup exactly when the group is solvable, and the number of steps is the derived length.

## Examples

Abelian groups have derived length at most one, \(S_3\) has length two, and \(S_n\) for \(n\ge 5\) is not solvable.

To check your understanding, iterate commutators, count the steps and check the abelian case.

The derived series is the standard witness of solvability.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (The derived series terminates exactly for solvable groups)

Define $G^{(0)} = G$ and $G^{(i+1)} = [G^{(i)}, G^{(i)}]$. Then $G$ is solvable exactly when $G^{(n)} = \{e\}$ for some $n$, and the least such $n$ is the derived length.

## Proof

Each $G^{(i+1)}$ is normal in $G^{(i)}$ with abelian quotient $G^{(i)}/G^{(i+1)}$, so a terminating derived series is a subnormal series with abelian factors, giving solvability. Conversely, if $G = G_0 \trianglerighteq \cdots \trianglerighteq G_n = \{e\}$ has abelian factors, then $[G, G] \le G_1$ by the universal property of abelianisation, and inductively $G^{(i)} \le G_i$, so $G^{(n)} = \{e\}$.

## Worked example

Compute the derived series of $D_4$.

**Step 1.** $D_4' = \langle r^2\rangle$, since the abelianisation is $V_4$.

**Step 2.** $\langle r^2\rangle$ is central, so its commutator subgroup is trivial.

**Step 3.** The series is $D_4 \trianglerighteq \langle r^2\rangle \trianglerighteq \{e\}$.

**Answer.** $D_4$ has derived length $2$.

**Check.** The factors are $V_4$ and $C_2$, both abelian, and the length matches the class of the group being $2$ as well.

### Counterexample

The derived series can be strictly shorter than the lower central series, so solvability does not bound nilpotency class. For $S_3$ the derived series is $S_3 \trianglerighteq A_3 \trianglerighteq \{e\}$, of length $2$, while the lower central series is $S_3 \trianglerighteq S_3 \trianglerighteq \cdots$ never reaching $\{e\}$, since $[S_3,S_3] = A_3$ and $[S_3,A_3] = A_3$. The two series measure different things.
