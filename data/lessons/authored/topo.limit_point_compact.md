# Limit point compactness

Limit point compactness studies limit point compactness asks every infinite subset to have an accumulation point. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Finite sets

Finite sets starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Interval compactness

Interval compactness carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Equivalence in metric spaces

Equivalence in metric spaces interprets the result and checks it against the definition. Compare with a second example and state what the answer means in limit point compactness.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem

**Theorem.** For a $T_1$ space $X$, limit point compactness implies countable compactness, and for a metric space limit point compactness, compactness and sequential compactness are equivalent.

## Proof

Assume $X$ is $T_1$ and every infinite subset has a limit point. Let $\{x_n\}$ be a sequence in $X$. If some value is taken infinitely often, that value is a limit of a constant subsequence. Otherwise the set of values is infinite, so it has a limit point $x$, and $T_1$ lets us choose $n_1 < n_2 < \cdots$ with $x_{n_k}$ in a nested family of neighbourhoods of $x$: at stage $k$ only finitely many of the values lie outside the $k$-th neighbourhood because $x$ is a limit point and the space is $T_1$, so infinitely many remain to choose from. Hence a convergent subsequence exists.

For a metric space, sequential compactness implies compactness: if an open cover had no finite subcover, build a sequence with no convergent subsequence by taking points at distance at least $1/n$ from the union of finitely many chosen sets, using total boundedness derived from sequential compactness; the failure of a Lebesgue number for the cover yields such points. Conversely compactness implies sequential compactness, which implies limit point compactness because an infinite set with no limit point is closed and discrete.

## Worked example

Take $X = [0,1]$ and the sequence $x_n = (-1)^n(1 + 1/n)$ truncated to $[0,1]$, say $x_n = 1/n$ for odd $n$ and $x_n = 1 - 1/n$ for even $n$.

**Step 1.** The set of values is infinite and has limit points $0$ and $1$.

**Step 2.** The odd subsequence converges to $0$, the even one to $1$.

**Step 3.** Both limits lie in $X$, so the sequence has convergent subsequences in $X$.

**Answer.** $X$ is limit point compact and sequentially compact, and it is compact, as the theorem predicts for a metric space.

**Check.** The open cover by $(1/n, 1]$ together with $[0, 1/n)$ for all $n$ has no finite subcover if the second family is replaced by sets that shrink faster, which shows why total boundedness matters in the proof.

### Counterexample

In a non-metrizable space the three notions diverge. Let $X = \{0,1\}^{[0,1]}$ with the product topology; it is compact, hence limit point compact, by Tychonoff. The sequence of coordinate functions $e_n$ has no convergent subsequence, because two distinct coordinates can be separated by an open set and a convergent subsequence would have to stabilise on each coordinate, which a subsequence of $e_n$ can do on only countably many coordinates at once. So compactness does not give sequential compactness outside metric spaces.
