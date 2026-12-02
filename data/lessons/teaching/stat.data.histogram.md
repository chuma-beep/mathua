# Histograms

**Histogram:** A graph of counts per interval. The range of the data is cut into bins, each value is counted in the bin that contains it, and each bar's height is the count. Unlike a bar graph, the bins are ordered numeric intervals of equal width.

## Bins and counts

The bins are usually half-open, such as $[10, 20)$, so each value belongs to exactly one bin. The bar height is the count, or the count divided by the total when relative frequencies are wanted. The shape that emerges, symmetric, skewed or bimodal, is the point of the display.

## Worked: reading a bin

1. Values 5, 12, 14, 19, 22, 25 with bins of width 10.
2. The bin $[10, 20)$ contains 12, 14 and 19.
3. So its bar has height 3, while $[0, 10)$ has height 1 and $[20, 30)$ has height 2.

## Choosing bin width

Too few bins hide the shape; too many turn noise into apparent structure. A common starting point is the square root of the sample size, adjusted so the bins land on round numbers. Comparing histograms across groups requires the same bins and, for unequal group sizes, relative frequencies rather than raw counts.

## Worked example

A sample of 25 observations is binned into intervals of width 10 with counts \(4, 7, 9, 5\). Find the density of each bar and verify that the total area is one when the heights are densities.

1. The relative frequencies are \(4/25=0.16\), \(7/25=0.28\), \(9/25=0.36\) and \(5/25=0.20\).
2. Dividing by the bin width 10 gives densities
\[
0.016,\quad 0.028,\quad 0.036,\quad 0.020
\]
per unit.
3. Each bar area is density times width, so the areas are \(0.16,0.28,0.36,0.20\).
4. They sum to \(1\), as a density must.

## Derivation

The height of a histogram bar is chosen so that its area, not its height, represents the share of observations in the bin. For a bin of width \(w\) holding \(c\) of \(n\) observations, the area must be \(c/n\), so the height is
\[
h=\frac{c}{nw}.
\]
With equal widths the factor \(1/(nw)\) is common, and the heights are proportional to the counts, which is why equal-width histograms can be read as counts. With unequal widths the counts alone mislead: a wide bin collects more observations simply because it is wide. Density removes that effect and lets bars of different widths be compared, and it is the quantity that converges to the probability density function as the sample grows and the bins shrink.

### Common mistake

Plotting counts when the bins have unequal widths makes a wide, sparse bin look like a peak. A second error is to treat the height of a density bar as a probability; only its area is a probability, and a density can exceed one when the bin is narrower than one unit.
