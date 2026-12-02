# The Continuity Theorem

**Continuity theorem:** a sequence of distributions converges weakly if and only if its characteristic functions converge pointwise to a function that is continuous at zero.

## Transforms identify laws

The theorem says that weak convergence of distributions is equivalent to pointwise convergence of their transforms, provided the limit is continuous at the origin. Because a characteristic function determines its distribution uniquely, recognising the limit transform identifies the limit law. This is the bridge between the analytic computation and the probabilistic conclusion.

## The role of continuity at zero

Continuity of the limit at the origin is the technical condition that prevents probability from escaping to infinity along the sequence. Without it the transforms could converge to a function that is not a characteristic function, and no limiting distribution need exist. The condition is exactly what tightness reduces to in the transform language.

## The central limit theorem

The main use of the theorem is to prove the central limit theorem, by showing that the transforms of the standardised sums converge to the normal transform. Once the limit transform is recognised, the theorem turns that analytic convergence into weak convergence of the distributions. The continuity theorem is the machinery that closes the argument.

## Theorem (Levy continuity theorem)

Let $X_n$ have characteristic functions $\varphi_n$ and let $X$ have characteristic function $\varphi$. Then $X_n\Longrightarrow X$ if and only if $\varphi_n(t)\to\varphi(t)$ for every $t$ and $\varphi$ is continuous at zero.

## Proof

One direction is immediate from the definition of weak convergence and the boundedness of $e^{itx}$. For the other, pointwise convergence of transforms plus continuity of the limit at zero gives tightness: a uniform bound on $|\varphi_n|$ near zero bounds the probability that $|X_n|$ is large, so every subsequence has a further weakly convergent subsequence. Its limit has transform $\varphi$ by the first direction, and $\varphi$ determines a unique law, so every subsequence has the same limit and the whole sequence converges to it. Continuity of $\varphi$ at zero is what rules out mass escaping to infinity.

## Worked example

Binomial variables $X_n$ with $n$ trials and success probability $2/n$ converge in distribution to a Poisson variable with mean $2$. Verify the limit numerically at zero.

**Step 1.** $\varphi_n(t)=(1-\tfrac2n+\tfrac2ne^{it})^n\to e^{2(e^{it}-1)}$, the Poisson transform.

**Step 2.** At $n=1000$, $P(X_n=0)=(1-0.002)^{1000}=0.1351$.

**Step 3.** The Poisson limit gives $e^{-2}=0.1353$.

**Answer.** The masses at zero agree to two decimal places, $0.1351$ against $0.1353$.

**Check.** The transform limit $e^{2(e^{it}-1)}$ is continuous at zero and equals one there, so the continuity hypothesis holds and the convergence in distribution is justified rather than merely plausible.

### Common mistake

checking pointwise convergence of transforms without the continuity-at-zero condition. A sequence of normal variables with means $n$ has transforms $e^{int-t^2/2}$ that converge pointwise to zero for $t\neq0$ but to one at $t=0$; the limit is discontinuous at zero and no limiting distribution exists.
