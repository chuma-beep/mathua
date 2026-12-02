# Stationary Distributions

**Stationary distribution:** a probability vector $\pi$ that the transition matrix leaves unchanged, $\pi P = \pi$, so the law of the state does not vary in time.

## The balance equations

Stationarity says that the probability flowing into each state equals the probability flowing out, so the distribution is unchanged after one step. Writing the equations out and solving gives the stationary law. For a two-state chain the flow balance gives the stationary probability of state one as the upward rate divided by the sum of the two rates.

## Worked: a two-state chain

A chain moves from state zero to state one with probability nought point three and from state one to state zero with probability nought point seven. The stationary probability of state one is nought point three divided by the sum nought point three plus nought point seven, which is 0.3. At stationarity the chance of being in state one barely exceeds the chance of being in state zero because the downward rate is higher.

## Existence and uniqueness

A finite chain that is irreducible, meaning every state can be reached from every other, and aperiodic has a unique stationary distribution, and the distribution after many steps converges to it regardless of the starting point. If the chain is not irreducible there may be several stationary laws. These are the standard sufficient conditions for the long-run behaviour to be well defined.

## Theorem (Existence and uniqueness of a stationary distribution)

Let \(P\) be the transition matrix of an irreducible Markov chain on a finite state space. Then there is exactly one probability vector \(\pi\) with \(\pi P=\pi\), and it satisfies
\[
\pi_j=\frac{1}{\mathbb{E}_j[T_j]},
\]
where \(T_j\) is the first return time to \(j\).

## Proof

Existence: fix a state \(i\) and let \(T_i\) be its first return time. Irreducibility makes \(T_i\) finite almost surely and integrable on a finite space. Define
\[
\pi_j=\frac{1}{\mathbb{E}_i[T_i]}\sum_{n=0}^{\infty}P_i(X_n=j,\ T_i>n).
\]
This is the expected number of visits to \(j\) before returning to \(i\), normalised by the expected return time. Conditioning on the first step and using the Markov property shows that \(\pi P=\pi\), and the normalisation makes it a probability vector.

Uniqueness: if \(\pi\) and \(\nu\) are stationary, then for every \(n\), \(\pi=\pi P^n\) and \(\nu=\nu P^n\). Irreducibility means that for each pair \((i,j)\) there is some \(n\) with \(p^{(n)}_{ij}>0\). If \(\pi_i>0\) and \(\nu_i=0\), then \(\nu_j\ge\nu_i p^{(n)}_{ij}=0\) for all \(j\), contradicting that \(\nu\) has total mass one. Hence the two vectors have the same support, and a standard ratio argument on the detailed balance of the Cesaro limits forces \(\pi=\nu\).

### Common mistake

A stationary distribution does not imply that the chain converges to it from every starting state. A periodic chain, such as the two-state chain that alternates deterministically, has a stationary distribution \((1/2,1/2)\) but the law at even times is always concentrated on one state. Convergence needs aperiodicity as well.
