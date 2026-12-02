# Composite Rules

**Composite rules:** split the interval into many small pieces, apply a simple rule on each piece, and add the results, so the error falls with the width of the pieces.

## Many small pieces

A single trapezoid over a wide interval is inaccurate, but many narrow trapezoids together follow the curve closely. The composite rule applies the basic rule on each subinterval and sums. Interior sample points are shared by two neighbours, so in the composite trapezoid rule the two end values carry weight one half while every interior value carries weight one.

## Worked: a few subintervals

For the square function on the interval from nought to one with two subintervals, the width is one half and the sample values are nought, a quarter and one. The weighted sum is nought plus a quarter plus a half, times the width, giving 0.375. The exact value is one third, so the error has fallen from the single-trapezoid case as the pieces multiplied.

## The convergence rate

Because each piece contributes an error proportional to the cube of its width, the total error over a fixed interval is proportional to the square of the width, so halving the width quarters the error. For the composite Simpson rule the total error is proportional to the fourth power of the width, so halving it divides the error by sixteen. This is why composite rules are used in every serious quadrature routine.

## Theorem (composite rules sum the panels)

With $n$ panels of width $h=(b-a)/n$,
$$T_n=\frac h2\Bigl(f_0+2\sum_{i=1}^{n-1}f_i+f_n\Bigr),\qquad E_T=-\frac{(b-a)h^2}{12}f''(\xi),$$
and halving $h$ quarters the trapezoid error and divides the Simpson error by sixteen.

## Proof

Apply the single-panel rule to each subinterval and add; the interior values appear twice because each is shared by two panels. Summing the local remainders $-\frac{h^3}{12}f''(\xi_i)$ and using the mean value theorem for the average of the $f''(\xi_i)$ gives the global form with the common factor $(b-a)h^2/12$.

## Worked example

**Step 1.** Compute $T_2$ and $T_4$ for $\int_0^1e^x\,dx$.
**Step 2.** $T_2=0.25(1+2\cdot1.64872+2.71828)=1.75393$; $T_4$ adds the two quarter points: $0.125(1+2(1.28403+1.64872+2.11700)+2.71828)=1.72722$.
**Step 3.** The errors are $0.03565$ and $0.00894$, a ratio of $3.99$.

**Answer.** $T_4=1.72722$ with error $0.00894$, one quarter of $T_2$'s.

**Check.** Extrapolating with $p=2$: $T_4+(T_4-T_2)/3=1.72722-0.00890=1.71832$, accurate to $4\times10^{-5}$.

### Common mistake

doubling the panels but forgetting that the error falls with $h^2$, so expecting the same error at every refinement.
