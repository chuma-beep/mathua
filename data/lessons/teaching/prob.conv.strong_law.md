# The Strong Law of Large Numbers

**Strong law of large numbers:** independent, identically distributed observations with a finite mean have a sample mean that converges to that mean almost surely.

## The almost-sure statement

The strong law strengthens the weak law by making the convergence almost sure rather than merely in probability. For almost every outcome the running averages settle down to the population mean, not just typically. The conclusion is therefore about the whole sequence at once.

## The hypotheses

Independence, identical distribution and a finite mean are enough. A finite variance is not required, even though it makes the proof easier. This economy of assumptions is one of the reasons the strong law is regarded as the definitive statement about sample averages.

## Failure without a mean

When the mean does not exist the strong law can fail. The Cauchy distribution is the standard example: it is symmetric, yet its sample average never settles down, because the heavy tails keep producing large observations that reset the running mean. A finite mean is not a technical convenience; it is what the theorem is about.

## Theorem (the strong law of large numbers)

Let $X_1,X_2,\dots$ be independent and identically distributed with $E|X_1|<\infty$ and mean $\mu$. Then
$$\frac{X_1+\cdots+X_n}{n}\to\mu\quad\text{almost surely.}$$

## Proof

Assume first that $E[X_1^4]<\infty$ and $\mu=0$. Then $E[S_n^4]=nE[X_1^4]+3n(n-1)(E[X_1^2])^2=O(n^2)$, so
$$\sum_{n\ge1}P\bigl(|S_n|>n\varepsilon\bigr)\le\sum_{n\ge1}\frac{E[S_n^4]}{n^4\varepsilon^4}<\infty,$$
and Borel-Cantelli gives $S_n/n\to0$ almost surely along all $n$. For general bounded variables the same fourth-moment argument applies after centring. The general case removes the moment assumption by truncating at level $n$, applying the bounded case to the truncated variables and controlling the remainder with the hypothesis $E|X_1|<\infty$ and the Borel-Cantelli lemma.

### Common mistake

believing that a finite mean is a technical convenience that can be dropped. The Cauchy distribution has a symmetric density and no mean, and its running average does not settle: the average of $n$ independent standard Cauchy variables is again standard Cauchy, so it keeps the same spread at every $n$.
