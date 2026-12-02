# Random Variables

**Random variable:** A random variable is a measurable function $X$ from the sample space $\Omega$ to the real numbers. Measurability means that every set of the form $\{X \le x\}$ is an event.

## A function, not a number

The word random hides the definition: a random variable is an ordinary function, and its randomness comes entirely from the probability on its domain. It assigns a real number to each outcome. Measurability ensures that the sets a probability is asked about are members of the sigma-algebra, so quantities such as $P(X \le x)$ are well defined.

## Worked: the indicator variable

For an event $A$, the indicator $\mathbf{1}_A$ takes the value one on $A$ and zero outside. It is a random variable, and its expectation is $P(A)$. Indicators turn set statements into arithmetic and are the smallest pieces from which more complicated random variables are built by summing and scaling.

## Discrete and continuous

A random variable is discrete when it takes countably many values, and continuous when its distribution is given by a density. The two cases need different bookkeeping: masses for the discrete case and integrals for the continuous one. Some variables are mixed, with both a continuous part and atoms of positive probability, which is why the distribution function is the general description that covers every case.

## Theorem (random variables are measurable functions)

A random variable is a function $X:\Omega\to\mathbb R$ such that $\{X\le x\}\in\mathcal F$ for every $x$. Then the distribution function $F(x)=P(X\le x)$ determines all probabilities of the form $P(X\in B)$ for Borel $B$.

## Proof

The sets $\{X\le x\}$ are required to be events so that $P$ can be applied. The class of Borel sets $B$ with $\{X\in B\}\in\mathcal F$ contains all rays $(-\infty,x]$ and is closed under complements and countable unions, hence contains the whole Borel $\sigma$-algebra. The distribution function captures the probabilities of the generating rays, so it captures all of them.

## Worked example

Let $X$ be the number of heads in two tosses, on $\Omega=\{HH,HT,TH,TT\}$ with equal probabilities.

**Step 1.** $X(HH)=2$, $X(HT)=X(TH)=1$, $X(TT)=0$.

**Step 2.** $\{X\le1\}=\{HT,TH,TT\}$, an event.

**Step 3.** $F(0)=0.25$, $F(1)=0.75$, $F(2)=1$.

**Answer.** $X$ takes values $0,1,2$ with probabilities $0.25,0.5,0.25$, and $F$ is a step function with those jumps.

**Check.** $F$ is nondecreasing with right limits, jumping exactly at $0,1,2$ by the point masses.

### Common mistake

treating $X$ as a number rather than a function. Two different random variables on the same space can share a distribution, as $X$ and $2-X$ here do.
