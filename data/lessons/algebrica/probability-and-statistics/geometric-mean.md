> Content sourced from [Algebrica](https://algebrica.org/geometric-mean/), CC BY-NC 4.0

## What is the geometric mean?

The **geometric mean** belongs to the family of power means. Unlike the simple [arithmetic mean](<arithmetic-mean/>), it is based on the product of the elements rather than their sum, making it especially useful for measuring average rates of growth, returns over time, or quantities that vary multiplicatively. It captures the central tendency of data that evolves through proportional or percentage changes, offering a more accurate representation than the arithmetic mean when dealing with ratios, indices, or compound phenomena.


In general form, the geometric mean is expressed as:

\[M_g = \left( \prod_{i=1}^{n} x_i \right)^{\frac{1}{n}} \]

where \( x_1, x_2, \dots, x_n \) are positive values and \( n \) is the total number of elements.

  * The geometric mean can only be applied to a set of values whose overall product is positive, since the calculation involves both multiplication and the extraction of a [root](<../radicals/>).
  * Because it operates on products, the geometric mean is closely related to [exponential growth](<../exponential-function/>).
  * The geometric mean is always less than or equal to the arithmetic mean.


## Geometric mean logarithmic form

Another useful way to express the geometric mean is through its [logarithmic](<../logarithms/>) form. In this representation, the geometric mean of a set of positive values \( x_1, x_2, \ldots, x_n \) can be written as:

\[M_g = \exp\left(\frac{1}{n} \sum_{i=1}^{n} \ln x_i \right) \]

  * By taking logarithms, products are transformed into sums and exponents into multipliers, which greatly simplifies both computation and interpretation.
  * This formula shows that the geometric mean is the exponential of [arithmetic mean](<../arithmetic-mean>) of the logarithms of the data values.
  * The logarithmic form is especially convenient when dealing with numbers that span several orders of magnitude or when direct multiplication might cause computational issues.


## Example 1

Let’s consider the following data set of five positive values:

\(\mathbf{x_i}\)| Values  
---|---  
\(x_1\)| 2.0  
\(x_2\)| 3.5  
\(x_3\)| 4.0  
\(x_4\)| 5.5  
\(x_5\)| 6.0  
  
In this case, \( n = 5 \). Substituting the values, we get:

\[M_g = (2.0 \times 3.5 \times 4.0 \times 5.5 \times 6.0)^{\frac{1}{5}} \]

\[M_g = (924)^{\frac{1}{5}} \approx 3.93 \]

##### The geometric mean provides a sense of the typical multiplicative value within a dataset.While the arithmetic mean of these numbers is \( (2.0 + 3.5 + 4.0 + 5.5 + 6.0)/5 = 4.2 \), the geometric mean is slightly lower (3.93) because it gives less weight to higher values and more to lower ones.

Hence, the geometric mean of the series is approximately:

\[M_g \approx 3.93\]

## Example 2

Let’s see how the geometric mean can be applied to determine the overall average return of a stock over a given period. In finance, investment returns combine multiplicatively rather than additively, each month’s performance compounds with the previous ones, influencing the total outcome in a nonlinear way. The geometric mean naturally reflects this compounding effect, offering a more accurate measure of an asset’s true average growth rate than the arithmetic mean.


In the following example, we’ll calculate the geometric mean of Tesla’s monthly returns for the first five months of 2025 to estimate its average monthly performance across the period.

Month (2025)| Return  
---|---  
January| +12.4%  
February| –3.8%  
March| +7.6%  
April| +2.1%  
May| +4.5%  
  
When dealing with percentage returns, direct multiplication can quickly lead to very small or misleading values, especially when negative returns are involved. To handle this correctly, each percentage return \( x_i \) is first converted into a growth factor by adding 1 (that is, \( 1 + x_i \)). These factors are then multiplied together, the \( n \)-th root is taken, and finally, 1 is subtracted to bring the result back to percentage form.

\[M_g = \left[ \prod_{i=1}^{n} (1 + x_i) \right]^{\frac{1}{n}} - 1 \]


By considering the values for the five periods, we obtain:

\[\begin{align} M_g &= \left[(1.124) \times (0.962) \times (1.076) \times (1.021) \times (1.045)\right]^{\tfrac{1}{5}} - 1 \\\\[3pt] &= 1.0442 - 1 \\\\[3pt] &= 0.0442 \\\\[3pt] &= 4.42\% \end{align} \]

Therefore, the average monthly return of Tesla’s stock over the first five months of 2025 was approximately \(4.4\%\).

## Weighted geometric mean

In some cases, not all data points contribute equally to the overall result. The weighted geometric mean extends the idea of the standard geometric mean by assigning a weight \( w_i \) to each observation \( x_i \), reflecting its relative importance or frequency within the dataset. It is defined as:

\[M_{gw} = \left( \prod_{i=1}^{n} x_i^{w_i} \right)^{\frac{1}{\sum_{i=1}^{n} w_i}} \]

where \( x_i > 0 \) are the observed values and \( w_i > 0 \) are their associated weights.

  * The weighted geometric mean generalizes the simple geometric mean by introducing importance factors \( w_i \).
  * It ensures that larger or more relevant observations have a stronger influence on the final result.
  * When all weights are equal, the weighted geometric mean reduces to the standard geometric mean.


## Example 3

Let’s consider the same Tesla example as above, this time applying a set of arbitrary weights chosen according to the rationale shown in the note.

Month| Return| Weight  
---|---|---  
January| +12.4%| 3  
February| –3.8%| 1  
March| +7.6%| 2  
April| +2.1%| 1  
May| +4.5%| 3  
  
##### January, strong growth period, higher importance. February, Negative month, lower importance. March, partial recovery, medium weight. April, stable month, limited impact. May, positive performance, higher importance.


We now calculate the weighted geometric mean, taking into account the growth factors \((1 + x_i)\) and the corresponding weights \(w_i\) assigned to each observation. We obtain:

\[\begin{align} M_{gw} &= \left[(1.124)^3 \times (0.962)^1 \times (1.076)^2 \times (1.021)^1 \times (1.045)^3\right]^{\tfrac{1}{10}} - 1 \\\\[3pt] &= (1.8428)^{0.1} - 1 \\\\[3pt] &= 1.0630 - 1 \\\\[3pt] &= 0.0630 \\\\[3pt] &= 6.30\% \end{align} \]

##### In this case, the exponent \( \tfrac{1}{10} \) is obtained as the reciprocal of the sum of all weights.Since the weights assigned to each month are \( w_i = {3, 1, 2, 1, 3} \), their total is \( \sum w_i = 10 \).

Therefore, after applying the chosen weights, Tesla’s weighted average monthly return for the first five months of 2025 was approximately \(6.30\%\) slightly higher than the unweighted value due to the greater influence of months with positive performance.

## Worked example

An investment rises 20 percent in one year and falls 20 percent in the next. Find the constant annual rate that would produce the same final value, and compare it with the arithmetic mean of the two yearly factors.

1. The yearly factors are \(1.20\) and \(0.80\).
2. Their product is \(0.96\), so after two years the investment is worth 96 percent of its starting value.
3. The geometric mean factor is
\[
\sqrt{1.20\cdot 0.80}=\sqrt{0.96}\approx 0.9798.
\]
4. The equivalent constant rate is therefore about \(-2.02\) percent per year.
5. The arithmetic mean of the factors is \((1.20+0.80)/2=1.00\), which would suggest no change at all and is wrong.

## Derivation

Let the yearly factors be \(r_1,\dots,r_n\), so the final value is \(W_0\prod r_i\). A constant factor \(g\) producing the same final value must satisfy
\[
g^n=\prod_{i=1}^{n} r_i,
\]
and therefore
\[
g=\left(\prod_{i=1}^{n} r_i\right)^{1/n}.
\]
Taking logarithms turns the product into a sum,
\[
\log g=\frac{1}{n}\sum_{i=1}^{n}\log r_i,
\]
so the logarithm of the geometric mean is the arithmetic mean of the logarithms. This is why the geometric mean is the natural average for multiplicative quantities: it averages in the scale where compounding is additive. The identity holds for positive factors only, since a negative or zero factor has no real logarithm and the product could change sign.

### Common mistake

The arithmetic mean of factors answers a different question, the value of a single period whose gain equals the sum of the observed gains. It does not compound, so it overstates the long-run growth whenever the factors vary. Averaging percentage changes directly is worse still: \(+20\%\) and \(-20\%\) average to zero, yet the investment lost 4 percent.
