> Content sourced from [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Solving Inequalities Graphically

In this text, we have mostly focused on  solving inequalities algebraically . While we have had some practice solving  inequalities graphically  with technology, we want to solidify those skills. Solving using graphing is special because the graphing utility we use can do much of the heavy lifting and all that is left is to analyze the graph that is shown to us. So let's let our favorite graphing program make some graphs for us and then we can interpret the results.

## Solving Inequalities Graphically

**Example**

Business leaders and professionals around the world concern themselves with money and how to grow their wealth. While a vast majority of people who live in the United States own few or no stocks, the stock market is important to learn about for anyone interested in earning a retirement. Stock owners need to know when to buy or sell their stocks to make a profit and the most essential tool to do so is the ability to read a graph. Let's examine a graph of the actual closing value of Apple (AAPL) stock from June 3, 2019 to August 6, 2019.
If a person bought the stock on June 6, when the stock was valued at $$\$185$$ per share, and they wanted at least a $$\$20$$ per share profit, during what days could they have sold that stock?

If we want a $$\$20$$ per share profit, then we should be interested in stock prices of $$\$205$$ or more. Let's draw a line at $y=205$, representing the price of $$\$205$$, and find any days when the stock was on or above that line. According to the graph, there are several dates in question in starting in late July. Let's zoom in on those dates to read our solutions better.
With a zoomed-in and rescaled graph, we can clearly see the dates that would have resulted in a $$\$20$$ per share profit. Those dates were July 15, 16, 18, 22, 23, 24, 25, 26, 29, 30, 31, and August 1. Keep in mind that the stock market is closed on weekends and holidays, so we are only counting the solid dots as our solutions.
Let's turn to an example involving a linear equation.

**Example**

Solve the inequality $3x-2\lt7$ graphically.

To solve any inequality (or equation) graphically, we first take each side of the equation and graph $y=\text{"left hand side"}$ and $y=\text{"right hand side"}$. In this case, that would be $y=3x-2$ and $y=7$. Now we can see that the graphs of $y=3x-2$ and $y=7$ intersect at the point $(3,7)$.
Since we are trying to solve the inequality $3x-2\lt7$, we need to examine the graph for where (what $x$-values) the graph of $y=3x-2$ is below the graph of $y=7$. This happens for $x$-values less than 3. So we would say that the solution set to $3x-2\lt7$ is $(-\infty,3)$. It is review to solve the inequality algebraically to verify our result.
## Solving Absolute Value and Quadratic Inequalities Graphically

Recall in  Section  that we learned that graphs of absolute value function are in general shaped like "V"s. We can now solve some absolute value inequalities graphically.

**Example**

Graphically solving the inequality $\abs{2x-1} \le 5$ means looking for the $x$-values where the graph of $y=\abs{2x-1}$ is below (or touching) the line $y=5$. On the graph the highlighted region of $y=\abs{2x-1}$ is the portion that is below the line $y=5$, and the $x$-values in that region are $[-2,3]$.

*$y=\abs{2x-1}$ and $y=5$*

**Example**

Solve the inequality $\abs{\frac{2}{3}x+1} \lt 3$ graphically.

To solve the inequality $\abs{\frac{2}{3}x+1} \lt 3$, we will start by making a graph with both $y=\abs{\frac{2}{3}x+1}$ and $y=3$.

The portion of the graph of $y=\abs{\frac{2}{3}x+1}$ that is below $y=3$ is highlighted and the $x$-values of that highlighted region are trapped between $-6$ and 3: $-6 \lt x \lt 3$. That means that the solution set is $(-6,3)$. Note that we shouldn't include the endpoints of the interval because at those values, the two graphs are *equal* whereas the original inequality was only *less than* and not equal.

![The V-shaped graph of y equals the absolute value of two thirds x plus one, crossed by y equals 3 at x equals minus 6 and x equals 3.](/diagrams/algebra/ineq-abs-two-thirds.svg)

The last examples had absolute value expressions being *less than* some value. We now need to investigate what happens when we have an absolute value expression that is *greater than* a value.

**Example**

To graphically solve the inequality $\abs{x-1} \gt 3$ would mean looking for the $x$-values where the graph of $y=\abs{x-1}$ is *above* the line $y=3$.

On the graph the highlighted region of $y=\abs{x-1}$ is the portion that is above the line $y=3$ and the $x$-values in that region can be represented by $(-\infty,-2)\cup(4,\infty)$.

*$y=\abs{x-1}$ and $y=3$*

**Example**

Solve the inequality $\abs{\frac{1}{3}x+2} \ge 6$ graphically.

To solve the inequality $\abs{\frac{1}{3}x+2} \ge 6$, we will start by making a graph with both $y=\abs{\frac{1}{3}x+2}$ and $y=6$.

The portion of the graph of $y=\abs{\frac{1}{3}x+2}$ that is above $y=6$ is highlighted and the $x$-values of that highlighted region are those below (or equal to) $-24$ and those above (or equal to) 12: $x \le -24 \text{ or } x \ge 12$. That means that the solution set is $(-\infty,-24]\cup[12,\infty)$.

![The V-shaped graph of y equals the absolute value of one third x plus two, crossed by y equals 3 at x equals minus 15 and x equals 3.](/diagrams/algebra/ineq-abs-one-third.svg)

Solving inequalities with quadratic expressions graphically is very similar to solving absolute value inequalities graphically.

**Example**

Graphically solve the following quadratic inequalities.

1. $42(x-2)^2-60 \geq 21x-39$
2. $42(x-2)^2-60 \lt 21x-39$

For both parts of this example, we start by graphing the equations $y=42(x-2)^2-60$ and $y=21x-39$ using graphing technology, and determining the points of intersection.

![The parabola y equals 42 times x minus 2 squared minus 60 and the line y equals 21x minus 39, meeting at (1, -18) and (3.5, 34.5).](/diagrams/algebra/ineq-parabola-line-intersections.svg)

1. To solve $42(x-2)^2-60 \ge 21x-39$, we need to determine where the $y$-values of the parabola are higher than (or equal to) those of the line. This region is highlighted in  Figure .

   We can see that $42(x-2)^2-60 \ge 21x-39$ for all values of $x$ where $x\le 1$ or $x\ge 3.5$. We can write this solution set in  interval notation  as $(-\infty,1]\cup[3.5,\infty)$ or in  set-builder notation  as $\{x\mid x\le 1 \text{ or } x\ge 3.5\}$.

   ![The parabola and line shaded where the parabola lies above the line, to the left of x equals 1 and to the right of x equals 3.5.](/diagrams/algebra/ineq-parabola-above-line.svg)
2. To now solve $42(x-2)^2-60 \lt 21x-39$, we will need to determine where the $y$-values of the parabola are *less* than those of the line. This region is highlighted in  Figure .

   So the solutions to this inequality include all values of $x$ for which $1\lt x \lt 3.5$. We can write this solution set in  interval notation  as $(1,3.5)$ or in  set-builder notation  as $\{x \mid 1 \lt x \lt 3.5\}$.

   ![The parabola and line shaded where the line lies above the parabola, between x equals 1 and x equals 3.5.](/diagrams/algebra/ineq-line-above-parabola.svg)

## Solving Compound Inequalities Graphically

**Example**

Figure  shows a graph of $y=f(x)$. Use the graph to solve the inequality $2\le f(x) \lt 6$.
To solve the inequality $2\le f(x) \lt 6$ means to find the $x$-values that give function values between 2 and 6, not including 6. We draw the horizontal lines $y=2$ and $y=6$. Then we look for the points of intersection and find their $x$-values. We see that when $x$ is between $-4$ and 4, not including $-4$, the inequality will be true. We have drawn the interval $(-4,4]$ along the $x$-axis, which is the solution set.

*Graph of $y=f(x)$ and the solution set to $2\le f(x) \lt 6$*

**Example**

Figure  shows a graph of $y=g(x)$. Use the graph to solve the inequality $-4\lt g(x) \le 3$.
To solve $-4\lt g(x) \le 3$, we first draw the horizontal lines $y=-4$ and $y=3$. To solve this inequality we notice that there are two pieces of the function $g$ that are trapped between the $y$-values $-4$ and 3.

The solution set is the compound inequality $(-2.1,0.7)\cup(2.4,3.2]$.

*Graph of $y=g(x)$ and solution set to $-4\lt g(x) \le 3$*

**Example**

Phuong is taking the standard climbing route on Mount Hood from Timberline Lodge up the Southside Hogsback to the summit and back down the same way. Her altitude can be very closely modeled by an absolute value function since the angle of ascent is nearly constant. Let $x$ represent the number of miles walked from Timberline Lodge, and let $f(x)$ represent the altitude, in miles, after walking for a distance $x$. The altitude can be modeled by $f\left(x\right)=2.1-0.3077\cdot\abs{x-3.25}$. Note that below Timberline Lodge this model fails to be accurate.

1. Solve the equation $f(x)=1.1$ graphically and interpret the results in the context of the problem.
2. Altitude sickness can occur at or above altitudes 1.5 miles. Set up and solve an inequality graphically to find out how far Phuong can walk the trail and still be under 1.5 miles of elevation.

1) First, we substitute the formula for $f(x)$ and simplify the equation.
   $$
   \begin{aligned}f(x)&=1.1 \\ 2.1-0.3077\cdot\abs{x-3.25} &=1.1\end{aligned}
   $$
   At this point, we should make a graph of both $y=2.1-0.3077\cdot\abs{x-3.25}$ and $y=1.1$ and find their intersections.

   Next, we should note that we are looking for the $x$-values of the intersections. These solutions are 0 and 6.5. According to the model, Phuong will be at 1.1 miles of elevation after walking about 0 miles as well as about 6.5 miles along the trail. This implies that Timberline Lodge is at 1.1 miles of elevation. In addition, it implies that the entire hike is 6.5 miles round trip, ending at Timberline Lodge again.

   ![The graph of f of x equals 2.1 minus 0.3077 times the absolute value of x minus 3.25, peaking at (3.25, 2.1) and meeting y equals 1.1 at x equals 0 and x equals 6.5.](/diagrams/algebra/ineq-climb-model.svg)
2) The inequality we are looking for will describe when the altitude is below 1.5 miles, but also above 1.1 miles based on the reality of the situation (since the model only works above Timberline lodge at 1.1 miles of altitude). Since $f(x)$ is the altitude, the inequality we need is $1.1\le f(x)\lt 1.5$, which becomes $1.1\le2.1-0.3077\cdot\abs{x-3.25}\lt 1.5$.

   Let's examine the graph again to solve this inequality: We are looking for places on the graph where the $y$-value is above 1.1, but also where the graph is below 1.5. To find this, we will draw in lines at both of those $y$-values and find intersections with $f$.
   The highlighted portions of the graph have $x$-values that satisfy the inequalities $0\le x\lt1.3 \text{ or } 5.2\lt x\le 6.5$.

   In conclusion, based both on our math and the reality of the situation, regions of the trail that are below 1.5 miles are those that are from Timberline Lodge (at 0 miles on the trail), to 1.3 miles along the trail and then also from 5.2 miles along the trail (and by now we are on our way back down) to 6.5 miles along the trail (back at Timberline Lodge). If we wanted to write this in interval notation, we might write $[0,1.3)\cup(5.2,6.5]$. There is a big portion along the trail (from 1.3 miles to 5.2 miles) that Phuong will be above the 1.5 mile altitude and should watch for signs of altitude sickness.

##

**Exercise**

The graph of the function $f$ is above the graph of the function $g$ between $x=6$ and $x=9$. How many solutions does the inequality $f(x)\gt g(x)$ have?

**Exercise**

Can the solution set to the inequality $h(x)\gt k(x)$ be the set of all real numbers? Why or why not?

**Exercise**

Can the solution set to the inequality $h(x)\gt k(x)$ be the empty set (, the inequality has no solutions)? Why or why not?

##

## Theorem (graphing a linear inequality in two variables)

The graph of $Ax+By<C$ is one open half-plane bounded by the line $Ax+By=C$, dashed because the line is excluded; with $\le$ or $\ge$ the line is solid and included. Which side to shade is decided by testing one point off the line.

## Proof

The line divides the plane into two connected open regions, and the continuous function $Ax+By-C$ cannot change sign within a region without vanishing, which would put the point on the line. So each region has a constant sign, and one test point determines it for the whole region.

## Worked example

Graph $2x-y<3$.

**Step 1.** Boundary line $2x-y=3$, dashed; it passes through $(0,-3)$ and $(1.5,0)$.

**Step 2.** Test the origin: $0-0=0<3$, true.

**Step 3.** Shade the side containing the origin.

**Answer.** The open half-plane above the line, the origin's side.

**Check.** $(0,0)$ is shaded and satisfies the inequality; $(2,0)$ gives $4<3$, false, and is on the other side.

### Common mistake

Shading by the sign of the $y$-coefficient instead of testing a point, which fails when the line has a positive slope.
