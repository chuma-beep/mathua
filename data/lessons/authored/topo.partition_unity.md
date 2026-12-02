# Partitions of unity

Partitions of unity studies a partition of unity turns local data into a global sum of functions. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## The sum

The sum starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Functions subordinate to a cover

Functions subordinate to a cover carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Support

Support interprets the result and checks it against the definition. Compare with a second example and state what the answer means in partitions of unity.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem

**Theorem.** Let $X$ be paracompact and Hausdorff and let $\{U_i\}$ be a locally finite open cover. Then there are continuous $\varphi_i \colon X \to [0,1]$ with $\operatorname{supp} \varphi_i \subset U_i$, locally finite supports, and $\sum_i \varphi_i = 1$ pointwise.

## Proof

Paracompactness and normality give, for each $i$, an open $V_i$ with $\overline{V_i} \subset U_i$ such that $\{V_i\}$ still covers $X$. By Urysohn's lemma there is $f_i \colon X \to [0,1]$ equal to $1$ on $\overline{V_i}$ and $0$ off $U_i$. Local finiteness of the cover makes $\sum_i f_i$ a finite sum near each point, hence continuous; it is positive everywhere because some $V_i$ contains the point. Set $\varphi_i = f_i / \sum_j f_j$.

## Worked example

Cover $S^1$ by $U_1 = S^1 \setminus \{(0,1)\}$ and $U_2 = S^1 \setminus \{(0,-1)\}$, parametrised by angle $\theta \in (0, 2\pi)$.

**Step 1.** Take $\psi_1(\theta) = \sin^2(\theta/2)$ and $\psi_2(\theta) = \cos^2(\theta/2)$, both positive on their charts.

**Step 2.** Their sum is $\sin^2(\theta/2) + \cos^2(\theta/2) = 1$ identically.

**Answer.** $\varphi_1 = \sin^2(\theta/2)$ and $\varphi_2 = \cos^2(\theta/2)$ form a partition of unity subordinate to the two charts.

**Check.** At $\theta = \pi$ (the point $(-1,0)$), $\varphi_1 = 1$ and $\varphi_2 = 0$, so the second chart contributes nothing there.

### Counterexample

Cover $\mathbb{R}$ by $U_n = (n, n+2)$, which is not locally finite: every point lies in infinitely many $U_n$. Bump functions $\psi_n$ supported in $U_n$ cannot be normalised, because $\sum_n \psi_n(x)$ is an infinite sum that diverges at every $x$. Local finiteness is the hypothesis that makes the denominator finite.
