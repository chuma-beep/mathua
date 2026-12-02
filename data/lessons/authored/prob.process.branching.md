# Branching processes

A branching process follows the size of a population in which each individual produces a random number of offspring. The offspring distribution determines the mean growth and the probability of extinction.

## Offspring distribution

Let the offspring counts have probabilities p0, p1 and p2. The mean offspring count is p1 plus twice p2. This mean controls whether the expected population grows, stays constant or shrinks.

## Extinction probability

The extinction probability is the smallest fixed point of the generating function in the unit interval. A mean of at most one forces extinction with probability one, apart from degenerate cases. A mean above one can leave a positive survival probability.

## Generation by generation

The probability of extinction by generation n is obtained by iterating the generating function from zero. The first step gives p0. The second step includes one individual producing one or two offspring, each of which must then die out.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section so the three moves stay connected.

## Theorem (extinction as the smallest fixed point)

Let \(p_k=P(X=k)\), let \(f(s)=\sum_{k\ge0}p_ks^{k}\) be the offspring generating function, and let \(m=f^{\prime}(1)\) be the mean offspring count. The extinction probability \(q\) is the smallest fixed point of \(f\) in \([0,1]\). If \(m\le1\) and \(p_1<1\), then \(q=1\); if \(m>1\), then \(q<1\).

## Proof

Let \(q_n=P(Z_n=0)\) be the probability that the process is extinct by generation \(n\), starting from one individual. Condition on the \(k\) children in the first generation: all of their lines must be extinct by generation \(n-1\), and the lines are independent, so
\[
q_n=\sum_{k\ge0}p_kq_{n-1}^{k}=f(q_{n-1}),\qquad q_0=0.
\]
Since \(f\) is increasing on \([0,1]\) and \(q_1=f(0)=p_0\ge0=q_0\), induction gives \(q_n\ge q_{n-1}\). The sequence increases and is bounded by \(1\), so it converges to some \(q\), and continuity of \(f\) gives \(q=f(q)\).

If \(r\) is any fixed point, then \(q_0=0\le r\), and \(q_n\le r\) follows by induction because \(f\) is increasing. Hence \(q\le r\), so \(q\) is the smallest fixed point.

When \(m\le1\) and \(p_1<1\), convexity of \(f\) with \(f(1)=1\) and \(f^{\prime}(1)=m\le1\) forces \(f(s)>s\) for \(s\in[0,1)\), so the only fixed point is \(1\). When \(m>1\), \(f(s)<s\) just below \(1\), while \(f(0)=p_0>0\), so a fixed point exists strictly below \(1\).

## Worked example

An individual has no children with probability \(1/4\) and two children with probability \(3/4\). Find the extinction probability.

The generating function is
\[
f(s)=\tfrac14+\tfrac34s^{2},
\]
and the mean is \(m=2\cdot\tfrac34=\tfrac32>1\). Fixed points solve
\[
s=\tfrac14+\tfrac34s^{2}
\quad\Longleftrightarrow\quad
3s^{2}-4s+1=0
\quad\Longleftrightarrow\quad
s=1\ \text{or}\ s=\tfrac13.
\]
The smallest fixed point in \([0,1]\) is \(1/3\).

**Answer.** \(q=1/3\), so the population survives forever with probability \(2/3\).

**Check.** Substitute the candidate back: \(f(1/3)=1/4+(3/4)(1/9)=1/4+1/12=1/3\). The other root is \(1\), which is always a fixed point. Because \(m=3/2>1\) the smaller root is the extinction probability, not \(1\).

### Common mistake

A mean offspring count above one does not make survival certain. It makes survival possible: here the process dies out with probability \(1/3\) and survives with probability \(2/3\). Certain survival needs \(m>1\) together with a smallest fixed point of \(0\), which happens only in degenerate cases.
