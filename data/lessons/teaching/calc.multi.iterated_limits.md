# Iterated Limits

**Iterated limits:** the limits taken by holding one variable fixed and then letting the other move; they can disagree with each other and with the double limit.

## Two ways to take a limit

A function of two variables has three limits of interest at a point: the double limit, where both variables approach together, and the two iterated limits, where one variable is fixed and the other moves first and then the first moves. Each is a genuine limit, and they need not agree. The double limit is the strongest: it controls the function along every path to the point, so if it exists it forces both iterated limits to exist and to equal it.

## The classic counterexample

The function that is the product of the two variables divided by the sum of their squares shows the gap. Along either axis the quotient is zero, so both iterated limits are zero and they agree with each other. Along the diagonal the quotient is one half, so different paths to the origin give different limits and the double limit does not exist. Agreement of the iterated limits is therefore not enough to conclude that the double limit exists, which is the trap this example exposes.

## The order of integration

The same issue explains why changing the order of integration in an improper double integral can change the answer. Fubini's theorem says that for a nonnegative integrand, or for an absolutely integrable one, the order does not matter, so when the two iterated integrals disagree the integrand must not be absolutely integrable. The iterated limits and the iterated integrals raise the same question, and the answer in both cases is that the strong condition buys the right to rearrange.

## Theorem (iterated versus simultaneous limits)

If the simultaneous limit $\lim_{(x,y)\to(a,b)}f(x,y)=L$ exists and the inner limits exist for each fixed value of the other variable, then both iterated limits equal $L$:
$$\lim_{x\to a}\Big(\lim_{y\to b}f(x,y)\Big)=\lim_{y\to b}\Big(\lim_{x\to a}f(x,y)\Big)=L .$$
The converse fails: equal iterated limits do not force a simultaneous limit.

## Proof

Fix $\epsilon>0$. Choose $\delta$ so that $0<\sqrt{(x-a)^2+(y-b)^2}<\delta$ implies $|f(x,y)-L|<\epsilon$. For any $x$ with $|x-a|<\delta$ and $x\neq a$, every $y$ with $|y-b|<\delta$ satisfies the disc condition, so $|f(x,y)-L|<\epsilon$; taking $y\to b$ and using the existence of the inner limit gives $\left|\lim_{y\to b}f(x,y)-L\right|\le\epsilon$. Letting $x\to a$ gives the first iterated limit. The symmetry of the argument gives the second. For the converse, see the worked example.

## Worked example

Let $f(x,y)=\dfrac{xy}{x^2+y^2}$ for $(x,y)\neq(0,0)$.

**Step 1.** For fixed $x\neq0$, $f\to0$ as $y\to0$, so the inner limit is $0$ and $\lim_{x\to0}\lim_{y\to0}f=0$.

**Step 2.** By symmetry the other order is also $0$.

**Step 3.** Along $y=x$ the function equals $\tfrac12$ for every $x\neq0$, so the limit along that path is $\tfrac12$.

**Answer.** Both iterated limits equal $0$, the simultaneous limit does not exist, and the two path limits disagree.

**Check.** Along $y=2x$ the value is $2x^2/(5x^2)=\tfrac25$, a third value, confirming that no single $L$ can work.

### Common mistake

Reporting the common value of the iterated limits as the double limit. Iterated limits probe two ordered paths only, while the double limit must hold along every path, and $xy/(x^2+y^2)$ is the standard witness.
