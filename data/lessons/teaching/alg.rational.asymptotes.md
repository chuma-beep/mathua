# Asymptotes of Rational Functions

**Asymptote:** a line that the graph of a function approaches ever more closely without meeting; for a rational function, vertical asymptotes come from the zeros of the denominator and horizontal ones from the degrees.

## Vertical asymptotes

A vertical asymptote occurs where the denominator is zero and the numerator is not, because the function grows without bound as the input approaches that value. Factoring the denominator locates the candidates, and each factor that does not also cancel from the numerator gives a true asymptote. A factor that cancels instead gives a hole, a single point missing from the graph rather than a barrier.

## Horizontal asymptotes

The horizontal asymptote is decided by the degrees of the numerator and denominator. When the denominator's degree is larger the horizontal asymptote is the horizontal axis; when the two degrees are equal it is the ratio of the leading coefficients; and when the numerator's degree is larger there is no horizontal asymptote, though a slanted one may appear. These three cases cover every rational function.

## Sketching the graph

The asymptotes are the scaffolding of a rational graph: they divide the plane into regions, and the curve lives within each region without crossing its own asymptotes. Plotting a few points and the intercepts fixes the shape, and the sign of the function near each vertical asymptote shows whether the curve rises or falls toward it. Holes from cancelled factors are marked as open circles.

## Theorem (vertical and horizontal asymptotes)

After cancelling common factors, a rational function has a vertical asymptote at each zero of the remaining denominator. If the numerator and denominator have degrees $m$ and $n$, the horizontal asymptote is $y=0$ when $m<n$, the ratio of leading coefficients when $m=n$, and there is none (a slant asymptote instead) when $m=n+1$.

## Proof

At a zero $c$ of the reduced denominator the numerator is nonzero, so the magnitude grows without bound as $x\to c$. For large $x$ divide numerator and denominator by $x^n$: the ratio tends to the ratio of leading coefficients when $m=n$ and to $0$ when $m<n$; when $m>n$ it grows, and polynomial division exhibits the linear part as a slant asymptote.

## Worked example

Analyse $f(x)=\dfrac{2x^2+1}{x^2-3}$.

**Step 1.** No common factor, so vertical asymptotes where $x^2=3$.

**Step 2.** Degrees equal, so the horizontal asymptote is $y=2/1=2$.

**Step 3.** At $x=10$: $f=201/97=2.0722$, approaching 2.

**Answer.** Vertical $x=\pm\sqrt3\approx\pm1.7321$, horizontal $y=2$.

**Check.** At $x=100$: $20001/9997=2.0007$, closing on the horizontal asymptote.

### Common mistake

Reporting a vertical asymptote at a zero that cancels, which is a hole in the graph, not an asymptote.
