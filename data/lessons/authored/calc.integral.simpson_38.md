# Simpson's three-eighths rule

## The three-eighths weights

The three-eighths rule fits a cubic through four equally spaced points. On one panel of width \(3h\) the weights are 1, 3, 3 and 1, giving \((3h/8)(f_0 + 3f_1 + 3f_2 + f_3)\). The weights sum to 8, which is what makes a constant function integrate exactly.

## The composite rule

The composite rule repeats that panel. With \(n\) a multiple of three and \(h = (b-a)/n\), interior nodes at multiples of three carry weight 2 and all other interior nodes carry weight 3, while the two ends carry weight 1. Each block of three subintervals is one panel of the basic rule.

## One panel by hand

One panel by hand: \(\int_0^3 x^3 dx\) with \(h = 1\) uses the values 0, 1, 8 and 27. The rule gives \((3/8)(0 + 3 + 24 + 27) = (3/8)(54) = 20.25\). The exact value is \(81/4 = 20.25\), so the rule is exact for a cubic, as the error term predicts.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

Apply the three-eighths rule to $\int_0^3 x^4\,dx$ with $h=1$ and compare with the exact value.

The nodes are $0,1,2,3$ and the values are $0,1,16,81$. The rule gives

$$I\approx\frac{3}{8}(0+3\cdot1+3\cdot16+81)=\frac{3}{8}(132)=49.5.$$

The exact value is $243/5=48.6$, so the error is $0.9$. The rule is exact for cubics but not for quartics, and the error is exactly the prediction $-(b-a)h^4f''''(\xi)/80=-(3)(1)(24)/80=-0.9$.

## Derivation

Fit the cubic through $(0,f_0),(1,f_1),(2,f_2),(3,f_3)$ and integrate it over $[0,3]$. Integrating the Lagrange basis polynomials gives the weights

$$\int_0^3 l_0=\frac38,\qquad \int_0^3 l_1=\frac98,\qquad \int_0^3 l_2=\frac98,\qquad \int_0^3 l_3=\frac38.$$

The moment checks confirm them: the weights sum to $3$, and they reproduce $\int_0^3 x\,dx=9/2$, $\int_0^3 x^2\,dx=9$ and $\int_0^3 x^3\,dx=81/4$. Because the rule integrates every cubic exactly, its error functional annihilates cubics and is a multiple of the fourth derivative at some interior point. Summing the panels with $h=(b-a)/n$ multiplies the local error by $n$ and gives the composite bound quoted above.
