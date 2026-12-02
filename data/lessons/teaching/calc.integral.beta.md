# The Beta Function

**Beta function:** the two-argument integral whose value at positive integers is a ratio of factorials, closely related to the gamma function and to binomial coefficients.

## The definition and the factorial form

The beta function is defined by an integral over the unit interval of the argument powers, and for positive integer arguments it equals the product of the factorials of one less than each argument, divided by the factorial of the sum of the arguments minus one. Reading it as a ratio of factorials makes it computable by hand for small integers and explains its symmetry: it does not change when the two arguments are swapped, because the definition and the factorial form are symmetric. It is the continuous analogue of the reciprocal of a binomial coefficient.

## The gamma relation

The beta function equals the product of the gamma functions of the two arguments divided by the gamma function of their sum. This identity converts every factorial ratio into a gamma ratio and extends the function to non-integer arguments. It is proved by changing variables in the product of two gamma integrals and identifying a beta integral in the result. The relation is the reason the beta function appears wherever beta-like integrals or binomial-looking coefficients arise.

## Where it is used

The beta function evaluates integrals of powers of the variable and of one minus the variable, which appear in probability, in the arcsine and beta distributions, and in the normalisation of the Student distribution. It also gives the value of the integral of a power of the sine or cosine over a half period, which is the standard reduction formula for those powers. Recognising a beta integral is usually faster than integrating by parts repeatedly.

## Worked example

Compute $B(3,2)$ from the gamma relation and check it against the defining integral.

$$\Gamma(3)=2,\qquad \Gamma(2)=1,\qquad \Gamma(5)=24,$$

so

$$B(3,2)=\frac{\Gamma(3)\Gamma(2)}{\Gamma(5)}=\frac{2\cdot 1}{24}=\frac{1}{12}.$$

The integral agrees:

$$B(3,2)=\int_0^1 t^{2}(1-t)\,dt=\frac{1}{3}-\frac{1}{4}=\frac{1}{12}.$$

The symmetry $B(3,2)=B(2,3)$ is visible in the integral after the substitution $t\mapsto 1-t$.

## Derivation

Start from the product of two gamma integrals,

$$\Gamma(p)\Gamma(q)=\int_0^\infty\int_0^\infty e^{-(u+v)}u^{p-1}v^{q-1}\,du\,dv.$$

Put $u=st$ and $v=s(1-t)$ with $s>0$ and $0<t<1$. Then $u+v=s$ and the Jacobian is

$$\left|\frac{\partial(u,v)}{\partial(s,t)}\right|=s.$$

The double integral becomes

$$\int_0^\infty e^{-s}s^{p+q-1}\,ds\int_0^1 t^{p-1}(1-t)^{q-1}\,dt=\Gamma(p+q)\,B(p,q).$$

Dividing by $\Gamma(p+q)$ gives the relation. For positive integers, $\Gamma(n)=(n-1)!$, so

$$B(m,n)=\frac{(m-1)!(n-1)!}{(m+n-1)!},$$

which is the reciprocal of $(m+n-1)$ times the binomial coefficient $\binom{m+n-2}{m-1}$.
