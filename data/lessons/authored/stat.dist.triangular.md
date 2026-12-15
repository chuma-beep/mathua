# The triangular distribution

A triangular distribution is bounded on an interval with a single peak inside it, described by a minimum, a maximum and a mode.

## Three parameters

A triangular distribution is a continuous probability distribution supported on the closed interval \([a, b]\) with a single peak at the mode \(c\), where \(a \le c \le b\). Write \(a\) for the minimum, \(b\) for the maximum and \(c\) for the mode. Its probability density function \(f(x)\) is zero outside \([a, b]\), rises linearly from 0 at \(a\) to its peak \(2/(b-a)\) at \(c\), and falls linearly back to 0 at \(b\):

\[
f(x)=
\begin{cases}
\dfrac{2(x-a)}{(b-a)(c-a)}, & a \le x \le c,\\[1.2ex]
\dfrac{2(b-x)}{(b-a)(b-c)}, & c \le x \le b,
\end{cases}
\]

and \(f(x)=0\) otherwise. With \(a=2\), \(b=8\) and \(c=5\), the density at the peak is \(2/6 = 1/3\), while the density at \(x=4\) is \(2(4-2)/((8-2)(5-2)) = 4/18 = 2/9\).

## The mean

The mean is \((a+b+c)/3\), a blend that gives the mode a third of the weight. For a of 2, b of 8 and c of 5 the mean is \(15/3 = 5\), equal to the mode because 5 is the midpoint of 2 and 8. Move the mode to 4 and the mean becomes \(14/3\), about 4.67, drawn toward the shorter side of the interval, where the density is higher.

## A worked triangle

The variance of a triangular distribution with minimum \(a\), maximum \(b\) and mode \(c\) is \(\operatorname{Var}(X) = (a^2 + b^2 + c^2 - ab - ac - bc)/18\).

Suppose a task takes between \(a=4\) and \(b=10\) minutes, most often \(c=5\). The mean is \((4+10+5)/3 = 19/3\), about 6.33 minutes, which is below the interval midpoint of 7 because the mode sits near the low end. Substituting into the variance formula gives \((16+100+25-40-20-50)/18 = 31/18\), about 1.72, so the standard deviation is about 1.31 minutes.

The distribution is popular in project planning because three numbers that a practitioner can actually supply are enough to describe it.

## Worked example

A delivery takes between 1 and 7 minutes, with a most likely time of 3 minutes. Find the density at the peak, the probability of a delivery under 2 minutes and the mean.

1. The peak density is
\[
\frac{2}{b-a}=\frac{2}{6}=\frac13.
\]
2. The left side rises linearly from 1 to 3, so the area below 2 is a triangle of base 1 and height
\[
\frac{2(2-1)}{(3-1)(7-1)}=\frac{2}{12}=\frac16.
\]
Its area is \(\frac12\cdot1\cdot\frac16=\frac1{12}\), so \(P(X<2)=1/12\).
3. The mean is
\[
\frac{a+b+c}{3}=\frac{1+7+3}{3}=\frac{11}{3}\approx3.67.
\]
The mean lies below the interval midpoint 4 because the mode sits near the low end.

## Derivation

The density is
\[
f(x)=
\begin{cases}
\dfrac{2(x-a)}{(c-a)(b-a)}, & a\le x\le c,\\[1.2ex]
\dfrac{2(b-x)}{(b-c)(b-a)}, & c\le x\le b,
\end{cases}
\]
and zero outside. Each piece is a triangle with base \(c-a\) or \(b-c\) and height \(2/(b-a)\), so the total area is
\[
\frac12(c-a)\frac{2}{b-a}+\frac12(b-c)\frac{2}{b-a}=1.
\]
The distribution function on the left is the area of a similar triangle, \((x-a)^2/((c-a)(b-a))\), which produced the probability above. The mean follows from integrating \(x f(x)\) over the two pieces, or from the fact that the mean of a triangle is the average of its vertices weighted by area; the result \((a+b+c)/3\) gives the mode one third of the weight and each endpoint one third.

### Common mistake

The mode is not the mean unless \(c=(a+b)/2\). A triangular distribution with a mode near one end is asymmetric, and its mean is pulled toward the mode.
