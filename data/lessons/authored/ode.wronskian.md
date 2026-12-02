# The Wronskian

## A determinant that tests independence

The Wronskian of two functions is the determinant of the matrix of the functions and their derivatives. It is non-zero at a point exactly when the two are independent there, so a single number answers a question about independence.

That is its purpose: two solutions of a second-order equation are a basis precisely when their Wronskian does not vanish.

## The two powers case

For two powers the determinant collapses to a single term: the difference of the exponents times a power. Most of the algebra cancels because differentiating a power only changes its coefficient.

The power form is worth doing by hand once, since the general Wronskian is rarely computed in a first course.

## A non-zero value

A non-zero value at any point is enough to conclude independence on the interval, because solutions of a linear equation either have a Wronskian that vanishes everywhere or one that vanishes nowhere.

That dichotomy is the reason a single evaluation settles the question, and it is a property of linear equations rather than of determinants.

## Theorem (the Wronskian and independence)

For solutions $y_1,y_2$ of $y''+P(t)y'+Q(t)y=0$ with continuous coefficients on an interval $I$, the Wronskian $W=y_1y_2'-y_1'y_2$ satisfies Abel's identity
$$W(t)=W(t_0)\exp\Bigl(-\int_{t_0}^{t}P(s)\,ds\Bigr),$$
so either $W$ never vanishes on $I$ (and $y_1,y_2$ are a fundamental set) or $W\equiv0$ (and they are dependent).

## Proof

Differentiate: $W'=y_1y_2''-y_1''y_2$. Substitute $y_i''=-Py_i'-Qy_i$ to get $W'=-P(y_1y_2'-y_1'y_2)=-PW$, a separable linear equation whose solution is the identity. Because the exponential is never zero, the sign of $W$ is fixed on $I$; and $W\equiv0$ on $I$ means $y_1/y_2$ is constant wherever $y_2\neq0$, hence dependence.

## Worked example

For $y''+y=0$ take $y_1=\cos t$, $y_2=\sin t$.

**Step 1.** $y_1'=-\sin t$, $y_2'=\cos t$.

**Step 2.** $W=\cos^2t+\sin^2t=1$, never zero.

**Step 3.** Abel's identity with $P=0$ predicts the constant value $W(t_0)$, consistent.

**Answer.** $W\equiv1$; the pair is a fundamental set and the general solution is $C_1\cos t+C_2\sin t$.

**Check.** $W(0)=\cos0\cdot\cos0-\sin0\cdot(-\sin0)=1$ and $W(\pi/2)=0\cdot(-1)-1\cdot0\cdot$ ... evaluated directly, $W(\pi/2)=0\cdot0-(-1)(1)=1$ as well.

### Common mistake

Concluding dependence from $W(t_1)=0$ at a single point. Abel's identity shows that for solutions of a linear homogeneous equation a single zero forces $W\equiv0$, but for arbitrary functions a pointwise zero proves nothing.
