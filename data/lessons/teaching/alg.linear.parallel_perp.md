> Content sourced from [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Geometry of Lines

The equations of horizontal and vertical lines are special and distinguished from the equations other lines. Also, pairs of lines that are parallel or perpendicular to each other have interesting features and properties. This section examines all these geometric features of lines.

*Horizontal Line*

*Vertical Line*

*Two Parallel Lines*

*Two Perpendicular Lines*

## Horizontal Lines and Vertical Lines

We learned in  the section  that all lines can be written in  standard form . When either $A$ or $B$ equal 0, we end up with a horizontal or vertical line. Let's take the standard form line equation, $Ax+By=C$, and one at a time let $A=0$ and $B=0$ and simplify each equation.

$$
\begin{aligned}Ax+By&=C& Ax+By&=C \\ \substitute{0}x+By&=C& Ax+\substitute{0}y&=C \\ By&=C& Ax&=C \\ y&=\divideunder{C}{B}& x&=\divideunder{C}{A} \\ y&=k& x&=h\end{aligned}
$$

At the end we just renamed the constant numbers $\frac{C}{B}$ and $\frac{C}{A}$ to $k$ and $h$ because of tradition. What is important, is that you view $h$ and $k$ (as well as $A$, $B$, and $C$) as constants: numbers that have some specific value and don't change.

Think about one of these equations: $y=k$. It says that the $y$-value is the same no matter where you are on the line. If you wanted to plot points on this line, you are free to move to the left or to the right on the $x$-axis, but then you always move up (or down) by the same amount to make the $y$-value reach $k$. What does such a line look like?

**Example**

Let's plot the line with equation $y=3$. To plot some points, it doesn't matter what $x$-values we use. All that matters is that $y$ is always 3.

A line like the one in  the figure  is *horizontal*. It is  parallel to the horizontal axis. All the $y$-values of points on a horizontal line are the same. All lines with an equation in the form $y=k$ are horizontal lines.

**Example**

Let's plot the line with equation $x=5$. Points on the line always have $x=5$, so to make a graph, we must move right to 5 on the $x$-axis. From there, it does not matter if we move up or down, we would still be at a place where $x=5$.

A line like this is *vertical*, parallel to the vertical axis. All lines with an  equation in the form $x=h$ (or, in standard form, $Ax+0y=C$) are vertical.

A line like the one in  the figure  is *vertical*. It is parallel to the vertical axis. All the $y$-values of points on a vertical line are the same. All lines with an equation in the form $x=h$ are vertical lines.

**Example**

Zero Slope

In  the exercise , we learned that a horizontal line's slope is 0, because the $y$-values don't change as time moves on. So the numerator in the  slope formula  is 0. Now, if we know a line's slope and its $y$-intercept, we can use  slope-intercept form  to write its equation:

$$
\begin{aligned}y&=mx+b \\ y&=0x+b \\ y&=b\end{aligned}
$$

This gives us an alternative way to think about equations of horizontal lines. They have a certain $y$-intercept $b$, and they have slope 0.

We use horizontal lines to model scenarios where there is no change in $y$-values, like when Kato stopped for 12 hours (he deserved a rest)!

**Exercise**

Plotting Points

**Example**

Slope of a Vertical Line

What is the slope of a vertical line?  the figure  shows three lines passing through the origin, each steeper than the last. In each graph, you can see a slope triangle that uses a "run" of 1 unit.

If we continued making the line steeper and steeper until it was vertical, the slope triangle would still have a "run" of 1, but the "rise" would become larger and larger with no upper limit. The slope would be $m=\frac{\text{very large}}{1}$. Actually if the line is vertical, the "rise" segment we've drawn will never make contact with the line. So there won't be any "rise" to correspond with that "run". We usually say that the slope of a vertical line is *undefined*. You can also say that a vertical line "has no slope".

**Fact**

The slope of a vertical line is undefined.

**Remark**

Be careful not to mix up "no slope" (which means "its slope is undefined") with "has slope 0". If a line has slope 0, it *does* have a slope.

In sports, some players wear number 0. That's not the same thing as not having a number. This is similar to the situation where having slope 0 means you do have a slope, and is different from not having a slope.

**Exercise**

Plotting Points

**Example**

Let $x$ represent the price of a new 60-inch television at Target on Black Friday (which was $$\$650$$), and let $y$ be the number of hours you will watch something on this TV over its lifetime. What is the relationship between $x$ and $y$?

Well, there is no getting around the fact that $x=650$. As for $y$, without any extra information about your viewing habits, it could theoretically be as low as 0 or it could be anything larger than that. If we graph this scenario, we have to graph the equation $x=650$ which we now know to give a vertical line, and we get a vertical line.

![A vertical line at x = 650 on a graph of hours watched against the purchase price.](/diagrams/algebra/parallel-tv-vertical.svg)

![Two panels comparing a horizontal line with slope 0 and a vertical line with undefined slope.](/diagrams/algebra/parallel-horizontal-vertical.svg)

## Parallel Lines

What makes two lines parallel?

**Example**

Two trees were planted in the same year, and their growth over time is modeled by the two lines below. Use linear equations to model each tree's growth, and interpret their meanings in this context.

![Two parallel lines showing Tree 1 starting at 2 feet and Tree 2 at 5 feet, each rising 2 feet every 3 years.](/diagrams/algebra/parallel-two-trees.svg)

We can see Tree 1's equation is $y=\frac{2}{3}x+2$, and Tree 2's equation is $y=\frac{2}{3}x+5$. Both trees have been growing at the same rate, $\frac{2}{3}$ feet per year, or 2 feet every 3 years. The two lines have the same slope $\frac{2}{3}$. No matter which line we look at, moving rightward 3 units causes us to move upward 2 units, and so the two lines will never meet. They are parallel.

**Fact**

For any two non-vertical lines, they are parallel if and only if they have the same slope. (And any two vertical lines are parallel to each other.)

**Exercise**

**Exercise**

## Perpendicular Lines

The slopes of two perpendicular lines have a special relationship too. The figure below walks you through the relationship.

![The lines y = 2x and y = -x/2 crossing at a right angle, with slope triangles.](/diagrams/algebra/parallel-perpendicular.svg)

When the first line below has slope $m$, the second has slope

$$
 \frac{\Delta y}{\Delta x}=\frac{-1}{m}=-\frac{1}{m} 
$$

.

**Fact**

For two lines that are neither vertical nor horizontal, they are perpendicular to each  other if and only if the slope of one is the *negative reciprocal* of the slope of  the other. That is, if one has slope $m$, the other has slope $-\frac{1}{m}$.  (And a vertical line and a horizontal line are always perpendicular to each other.)

Another way to say this is that the product of the slopes of two perpendicular lines is $-1$ (assuming both of the lines have a slope in the first place). That is, if there are two perpendicular lines and we let $m_1$ and $m_2$ represent their slopes, then $m_1\cdot m_2=-1$.

Here are three pairs of perpendicular lines where we can see if the pattern holds.

*&#xA;&#x20;         $y=2x-2$ and $y=-\frac{1}{2}x+2$. Note the relationship between their
&#x20;         slopes: $2\cdot-\frac{1}{2}=-1$
&#x20;      &#x20;*

*&#xA;&#x20;         $y=-3x+4$ and $y=\frac{1}{3}x-3$. Note the relationship between their
&#x20;         slopes: $-3\cdot\frac{1}{3}=-1$
&#x20;      &#x20;*

*&#xA;&#x20;         $y=x$ and $y=-x$. Note the relationship between their slopes:
&#x20;         $1\cdot-1=-1$
&#x20;      &#x20;*

**Example**

Line $A$ passes through $(-2,10)$ and $(3,-10)$. Line $B$ passes through $(-4,-4)$ and $(8,-1)$. Determine whether these two lines are parallel, perpendicular or neither.

We will use the slope formula to find both lines' slopes:

$$
\begin{aligned}\text{Line }A\text{'s slope}&=\frac{y_2-y_1}{x_2-x_1}&\text{Line }B\text{'s slope}&=\frac{y_2-y_1}{x_2-x_1} \\ &=\frac{-10-10}{3-(-2)}&&=\frac{-1-(-4)}{8-(-4)} \\ &=\frac{-20}{5}&&=\frac{3}{12} \\ &=-4&&=\frac{1}{4}\end{aligned}
$$

Their slopes are not the same, so those two lines are not parallel.

The product of their slopes is $(-4)\cdot\frac{1}{4}=-1$, which means the two lines are perpendicular.

**Exercise**

##

**Exercise**

Explain the difference between a line that has no slope and a line that has slope 0.

**Exercise**

If you make a table of $x$- and $y$-values for a horizontal line what special thing will happen in one of the two columns?

**Exercise**

If you know two points on one line, and you know two points on a second line, what could you do to determine whether or not the two lines are perpendicular?

##

## Theorem (parallel and perpendicular slopes)

Two nonvertical lines are parallel exactly when their slopes are equal. They are perpendicular exactly when their slopes satisfy $m_1m_2=-1$, that is $m_2=-1/m_1$.

## Proof

Parallel lines have the same direction, so the same rise-to-run ratio. For perpendicularity, rotate a direction vector $(1,m_1)$ by $90^\circ$ to get $(-m_1,1)$, whose slope is $1/(-m_1)=-1/m_1$; the product of the slopes is then $-1$. Conversely $m_1m_2=-1$ makes the direction vectors orthogonal, since $(1,m_1)\cdot(1,m_2)=1+m_1m_2=0$.

## Worked example

Find the line through $(2,5)$ perpendicular to $y=\tfrac23x+1$.

**Step 1.** The given slope is $\tfrac23$.

**Step 2.** Perpendicular slope: $-3/2$.

**Step 3.** Point-slope: $y-5=-\tfrac32(x-2)$, so $y=-\tfrac32x+8$.

**Answer.** $y=-\tfrac32x+8$.

**Check.** The product of slopes is $\tfrac23\cdot(-\tfrac32)=-1$, and at $x=2$ the value is 5.

### Common mistake

Using the negative reciprocal of the intercept instead of the slope, or forgetting the sign reversal.
