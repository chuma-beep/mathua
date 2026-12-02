> Content sourced from [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Exploring Two-Variable Data and Rate of Change

This section is about making observations about data and the patterns that you might see. In some cases, we are able to turn those observations into useful mathematical calculations.

## Modeling data with two variables

Math helps us understand data from the world around us. We can use what we discover to understand the world better and make better decisions. Here's an example with economic data from the US, plotted in a Cartesian plane.

For the years from 2000 to 2021, consider what percent of American wealth was held by the wealthiest 1% of Americans. The table below gives the numbers (source: [FEE.org](https://fee.org/articles/the-top-1-hold-a-record-amount-of-wealth-in-the-us-here-s-how-much-and-why/)), but any pattern there might not be apparent when looking at the data organized this way. Plotting the data in a Cartesian coordinates system can make an overall pattern or trend become visible.

| year | % | year | % |
|---:|---:|---:|---:|
| 2000 | 28.5 | 2011 | 29.4 |
| 2001 | 27.0 | 2012 | 29.5 |
| 2002 | 26.0 | 2013 | 30.2 |
| 2003 | 25.0 | 2014 | 30.5 |
| 2004 | 27.3 | 2015 | 31.1 |
| 2005 | 27.7 | 2016 | 31.2 |
| 2006 | 28.7 | 2017 | 31.0 |
| 2007 | 29.0 | 2018 | 31.0 |
| 2008 | 29.1 | 2019 | 30.9 |
| 2009 | 27.0 | 2020 | 30.2 |
| 2010 | 28.4 | 2021 | 32.1 |

*Table: Share of all income held by the top 1% of wage earners, 2000 to 2021*

![A scatter plot of the percentage of United States wealth held by the wealthiest 1% for each year from 2000 to 2021.](/diagrams/statistics/top-one-percent-wealth-scatter.svg)
*Share of all income held by the top 1% of wage earners*

What observations do you see now that you couldn't easily see from the numbers in the table? Do you see evidence of the COVID pandemic? Evidence of the Great Recession of 2008?

Overall, do you see a larger pattern with wealth distribution? Assuming that you see the rising pattern, is it easier to see that with the graph than with the table?

## Patterns in Tables

**Example**

Find a pattern in each table, using only the table itself. What is the missing entry in each table? Can you describe each pattern in words and/or mathematics?

*Patterns in 3 tables*



*Patterns in 3 tables*

Generally in a table with two columns of data, we can think of the table as *assigning* value on the right to each value on the left. The first table *assigns*"white" to "black", as its opposite. The second table *assigns*"Paris" to "France", as its capital city. The third table *assigns*10 to 5, as its double.
Only the third table in  the example  is a table of numbers. Let's examine that data graphically.
With the data plotted, and the question being what should happen when $x$ is 5, our eyes can converge to the point $(5,10)$ and we conclude the missing value will be 10. Graphically, we didn't have to use the observation that the $y$-values were twice the $x$-values.

For each of the following tables, find an equation that describes the pattern you see. Numerical pattern recognition may or may not come naturally for you and you may want to use a graph to help visually process the numbers. Either way, pattern recognition is an important mathematical skill that anyone can develop. The solutions for these exercises offer some hints about what patterns you might look for.

**Exercise**

**Exercise**

**Exercise**

## Rate of Change

For an hourly wage-earner, the amount of money they earn depends on how many hours they work. If a worker earns $$\$15$$ per hour, then 10 hours of work corresponds to $$\$150$$ of pay. Working *one* additional hour will change 10 hours to 11 hours; and this will cause the $$\$150$$ in pay to rise by *fifteen* dollars to $$\$165$$ in pay. Any time we compare how one amount changes (dollars earned) as a consequence of another amount changing (hours worked), we are talking about a *rate of change*.

Given a table of two-variable data, between any two rows we can compute a *rate of change*.

**Example**

The following data, given in both table and graphed form, gives the counts of invasive cancer diagnoses in Oregon over a period of time. ()

Note the severe drop in 2020 is probably explained by under-diagnosing, when people were in quarantine at home and it was difficult to see a doctor for things like a cancer screening.

What was the *rate of change* in Oregon invasive cancer diagnoses between 2000 and 2010? The total (net) change in diagnoses over that timespan is

$$
 19887 - 17458 = 2429 
$$

meaning that there were 2429 more invasive cancer incidents in 2010 than in 2000. Since 10 years passed (which you can calculate as $2010-2000$), the rate of change is 2429 diagnoses per 10 years, or

$$
 \frac{2429\,\text{diagnoses}}{10\,\text{year}}=242.9\,\frac{\text{diagnoses}}{\text{year}} 
$$

We read that last quantity as "242.9 diagnoses per year". This rate of change means that between the years 2000 and 2010, there were 242.9 more diagnoses *each* year, on average. This is just an average over those ten years---it does not mean that the diagnoses grew by exactly this much each year.

**Exercise**

Use the data in  the example  to find the rate of change in Oregon invasive cancer diagnoses between 2000 and 2003.

Solution

And what was the rate of change between 2015 and 2020?

Solution

We are ready to give a formal definition for "rate of change". Considering our work from  the example  and  the exercise , we settle on:

**Definition**

Rate of Change

If $\left(x_1,y_1\right)$ and $\left(x_2,y_2\right)$ are two data points from a set of two-variable data, then the *rate of change* between them is

$$
 \frac{\text{change in y}}{\text{change in x}}=\frac{\Delta y}{\Delta x}=\frac{y_2-y_1}{x_2-x_1} 
$$

. The Greek letter delta, $\Delta$, is used to represent "change in" since it is the first letter of the Greek word for "difference".

In  the example  and  the exercise  we found three rates of change.  the figure  highlights the three pairs of points that were used to make these calculations.

Note how the larger the numerical rate of change between two points, the steeper the line is that connects them. Also when the $y$-values went down as you read the graph left-to-right, the rate of change was negative. This is such an important observation, we'll put it in an official remark.

**Remark**

The rate of change between two data points is related to the steepness of the line segment that connects those points.

1. The steeper the line, the larger the rate of change, and vice versa.
2. If one rate of change between two data points equals another rate of change between two different data points, then the corresponding line segments will have the same steepness.
3. We always measure rate of change from left to right. When a line segment between two data points slants up from left to right, the rate of change between those points will be positive. When a line segment between two data points slants down from left to right, the rate of change between those points will be negative.

In the solution to  the exercise , the key observation was that the rate of change from one row to the next was constant: 3 units of increase in $y$ for every 1 unit of increase in $x$. Graphing this pattern in  the figure , we see that every line segment here has the same steepness, so the whole picture is a straight line.

Whenever the rate of change is constant no matter which two $(x,y)$-pairs (or data pairs) are chosen from a data set, then you can conclude the graph will be a straight line *even without making the graph*. We call this kind of relationship a *linear* relationship. We'll study linear relationships in more detail throughout this chapter. Right  now in this section, we feel it is important to simply identify if data has a linear relationship or not.

**Exercise**

**Exercise**

**Exercise**

Let's return to the data that we opened the section with, in  the figure . Is that data linear? Well, yes and no. To be completely honest, it's not linear. It's easy to pick out pairs of points where the steepness changes from one pair to the next. In other words, the points do not line up into a single straight line.

However if we step back, there does seem to be an overall upward trend that is captured by the line overlaying the data in  the figure . Points on the overlaid line *do* have a linear pattern. Let's estimate the rate of change between some pair of points on this line. We are free to use any pair of points to do this, so let's make this calculation easier by choosing points we can clearly identify on the graph: $(2005,27.7)$ and $(2018,31)$.

![A scatter plot of the percentage of United States wealth held by the wealthiest 1% from 2000 to 2021, with a straight trend line overlaid and the points (2005, 27.7) and (2018, 31) labelled.](/diagrams/statistics/top-one-percent-wealth-trend.svg)
*Share of all income held by the top 1%, United States, 2000–2021*

The rate of change between those two points is

$$
 \frac{(31-27.7)\,\text{pct. points}}{(2018-2005)\,\text{years}}=\frac{3.4\,\text{pct. points}}{13\,\text{years}}\approx0.2615\,\frac{\text{pct. points}}{\text{year}} 
$$

So we might say that *on average*, the rate of change expressed by this data is 0.2615 percentage points per year.

##

**Exercise**

Given a table of data with $x$- and $y$-values, explain how to calculate the rate of change from one row to the next.

**Exercise**

If there is a table of data with $x$- and $y$-values, and the plot of all that data makes a straight line, what is true about the rates of change as you move from row to row in the table?

**Exercise**

What does it mean for a rate of change to be positive versus negative?

##

## Worked example

Two samples have the same range:
\[
A: 0,\ 48,\ 49,\ 50,\ 52,\ 100
\qquad
B: 0,\ 10,\ 25,\ 75,\ 90,\ 100.
\]
Compute the range and the standard deviation of each and explain what the range fails to detect.

1. Both ranges are \(100-0=100\).
2. For \(A\) the mean is 49.83 and the deviations are about \(-49.83,-1.83,-0.83,0.17,2.17,50.17\), whose squares sum to roughly 5010, giving a variance near 835 and a standard deviation near 28.9.
3. For \(B\) the mean is 50 and the deviations are \(-50,-40,-25,25,40,50\), whose squares sum to 9450, giving a variance near 1575 and a standard deviation near 39.7.
4. The range is identical, but \(B\) is much more spread out because its values sit near the extremes instead of near the middle.

## Derivation

The range depends only on the two extreme order statistics. For \(n\) independent observations from a uniform distribution on \([a,b]\), rescale to \([0,1]\) and let \(R\) be the range. The probability that all observations lie in an interval of length \(r\) is \(n r^{n-1}(1-r)+r^n\), obtained by placing the interval's lower end at the minimum, so the density of \(R\) is \(n(n-1)r^{n-2}(1-r)\) and
\[
E[R]=n(n-1)\int_0^1 r^{n-1}(1-r)\,dr=\frac{n-1}{n+1}.
\]
The expectation approaches the full width only as \(n\) grows, so the raw range is a biased estimate of the span and its bias depends on sample size. Its breakdown point is zero, and it is blind to every observation between the extremes, which is exactly the information the standard deviation uses.
