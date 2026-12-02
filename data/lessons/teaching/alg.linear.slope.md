> Content sourced from [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Slope

In  Section , we saw that a steady, constant rate of change between points means there is a linear relationship between $x$ and $y$. A steady, constant rate of change has a special name, *slope*, and we'll explore slope more in this section.

## What is slope?

*Between successive points, the rate of change is always $1/2$.*

**Definition**

Slope

When $x$ and $y$ are two variables where the rate of change between any two  points is the same no matter which two points are used, we call this common rate of change the *slope*. Since having a constant rate of change means the graph will be a  straight line, it's also called the *slope of the line*.

Considering the definition for  rate of change , this means that when $x$ and $y$ are two variables where the rate of change between two points is always the same, then you can calculate slope, $m$, by finding two distinct data points $(x_1,y_1)$ and $(x_2,y_2)$, and calculating

$$
 m=\frac{\text{change in y}}{\text{change in x}}=\frac{\Delta y}{\Delta x}=\frac{y_2-y_1}{x_2-x_1} 
$$

.

A slope is a rate of change. So if there are units for the horizontal and vertical variables, then there will be units for the slope. The slope will be measured in $\frac{\text{vertical units}}{\text{horizontal units}}$. If the slope is nonzero, we say  that there is a *linear relationship* between $x$ and $y$. When the slope  is 0, we say that $y$ is *constant* with respect to $x$.

Here are some scenarios with different slopes. As you read each scenario, note how a slope is more meaningful with units.

- If a tree grows 2.5 feet every year, its rate of change in height is the same from year to year. So the height and time have a linear relationship where the slope is $2.5\,\text{ft}/$.
- If a company loses 2 million dollars every year, its rate of change in reserve funds is the same from year to year. So the company's reserve funds and time have a linear relationship where the slope is $-2$ million dollars per year.
- If Sakura is an adult who has stopped growing, her rate of change in height is the same from year to year---it's zero. So the slope is $0\,\text{in}/$. Sakura's height is constant with respect to time. Since the slope is zero, we don't say that Sakura's height and time have a linear relationship.

**Remark**

A useful phrase for remembering the definition of slope is "rise over run". Here, "rise" refers to "change in $y$", and "run" refers to "change in $x$". Be careful. As mentioned earlier, in mathematics the horizontal direction comes *first*. The phrase "rise over run" might make it sound like the vertical direction comes first, but that is misleading. (It's a bit awkward to say, but the phrase "run under rise" puts the horizontal change first.)

**Example**

Yara's Savings

On Dec. 31, Yara had only $$\$50$$ in her savings account. For the the new year, she resolved to deposit $$\$20$$ into her savings account each week, without withdrawing any money from the account. Yara keeps her resolution, and her account balance increases steadily by $$\$20$$ each week. That's a constant rate of change, so her account balance has a linear relationship with time, and the slope is $20\, \frac{\text{dollars}}{\text{wk}}$.

We can model the balance, $y$ (measured in dollars) in Yara's savings account $x$ weeks after she started making deposits with an equation. Since Yara started with $$\$50$$ and adds $$\$20$$ each week, then $x$ weeks after she started making deposits,

$$
 y = 50 + 20x 
$$

where $y$ is a dollar amount. Notice that the slope, $20\,\frac{\text{dollars}}{\text{wk}}$, is used as the multiplier for $x$, the number of weeks that have passed.

We can also examine Yara's savings using a table.

| Weeks after starting, x | Savings, y (dollars) |
|---|---|
| 0 | 50 |
| 1 | 70 |
| 2 | 90 |
| 5 | 150 |
| 10 | 250 |

In first rows of the table, we see that when $x$ increases by 1 (week), then $y$ increases by 20 (dollars). The row-to-row rate of change is $\frac{20\,\text{dollars}}{1\,\text{wk}} = 20\,\frac{\text{dollars}}{\text{wk}}$, which we already know is the slope. In any table showing a linear relationship, whenever $x$ increases by 1 unit, $y$ will increase by the slope.

In later rows, notice that the change in $x$ is larger than 1, but the change in $y$ is also larger than 20. The changes in $y$ have grown proportionally with the changes in $x$ and this keeps the *rate* of change steady. Looking in particular at the last two rows of the table, we see $x$ increases by 5 and $y$ increases by 100, which gives a rate of change $\frac{100\,\text{dollars}}{5\,\text{wk}} = 20\,\frac{\text{dollars}}{\text{wk}}$, which is once again the value of the slope.

On a graph of Yara's savings, we can "see" the rates of change between consecutive rows of the table by using *slope triangles*. These are right triangles showing how to  move horizontally, then vertically, to get from one point to another.

![A line graphing Yara's savings: at zero weeks the balance is 50 dollars, and each week adds 20 dollars. One slope triangle shows a run of 1 week against a rise of 20 dollars, and a larger one shows a run of 5 weeks against a rise of 100 dollars.](/diagrams/algebra/yara-savings-slope-triangles.svg)

Every slope triangle on the graph of Yara's savings has the same angles even though some are larger than others. Since the ratio of vertical change to horizontal change is always $20\, \frac{\text{dollars}}{\text{wk}}$. On any graph of any sloped line, we can draw a slope triangle and compute slope as "rise over run".

**Note**

Slope Triangles Above

Of course, we could draw a slope triangle on the top side of a line. This slope triangle works just as well for identifying "rise" and "run", but it emphasizes vertical change before horizontal change. For consistency with mathematical conventions, we will usually draw slope triangles that show the horizontal change first, followed by the vertical change, as in the figure above.

**Example**

The following graph of a line models the amount of gas, in gallons, in Kiran's gas tank as they drive their car. Find the line's slope, and interpret its meaning in this context.

![A line falling from 10 gallons at hour 0, showing the gas decreasing steadily.](/diagrams/algebra/slope-gas-tank.svg)

To find a line's slope using its graph, we first identify two points on it and then draw a slope triangle. Naturally, we would want to choose two points whose $x$- and $y$-coordinates are easy to identify exactly based on the graph. We choose the two points where $x=3$ and $x=6$, because they are right on grid line crossings:

![The same falling line with a slope triangle from 3 hours and 8 gallons to 6 hours and 6 gallons: run 3 hours, rise minus 2 gallons.](/diagrams/algebra/slope-gas-tank-triangle.svg)

Notice that the *change* in $y$ is negative, because the amount of gas is decreasing. Since we chose points with integer coordinates, we can easily calculate the slope:

$$
 \text{slope}=\frac{-2\,\text{gallons}}{3\,\text{hours}}=-\frac{2}{3}\,\frac{\text{gal}}{\text{h}} 
$$

. In the given context, this slope implies gas in the tank is *decreasing* at the rate of $\frac{2}{3}$$\text{gallon}/$. Since this slope is written as a fraction, another way to understand it is that Kiran is using 2 gallons of gas every 3 hours.

**Exercise**

**Exercise**

## Comparing Slopes

It's useful to understand when more than one line having different slopes appear on the same coordinate system.

**Example**

Effie, Ivan and Cleo are in a foot race.  the figure  models the distance each has traveled in the first few seconds. Each runner takes a second to accelerate up to their running speed, but then runs at a constant speed. So they are then traveling with a constant rate of change, and the straight line portions of their graphs have a slope. Find each line's slope, and interpret its meaning in this context. What comparisons can you make with these runners?

![Three rising lines for Effie, Ivan and Cleo, each curving up for the first second and then straightening.](/diagrams/algebra/slope-race.svg)

We will draw slope triangles to find each line's slope.

![Three small distance-time panels, one per runner, each with a slope triangle and its slope.](/diagrams/algebra/slope-race-triangles.svg)

Using  the slope equation , we have:

- Effie's slope is $\frac{8\,\text{m}}{3\,\text{s}}\approx2.666\,\frac{\text{m}}{\text{s}}$.
- Ivan's slope is $\frac{7\,\text{m}}{2\,\text{s}}=3.5\,\frac{\text{m}}{\text{s}}$.
- Cleo's slope is $\frac{8\,\text{m}}{2\,\text{s}}=4\,\frac{\text{m}}{\text{s}}$.

In a distance-over-time graph, the slope of a line represents speed. The slopes in these examples and the running speeds of these runners are measured in $\text{m}/$. A relationship we can see is that the more steeply a line is slanted, the larger the slope is. This should make sense because for each passing second, the faster runner travels farther, making a slope triangle's height taller. This means that we can tell that Cleo is the fastest runner (and Effie is the slowest) just by comparing the slopes $4>3.5>2.666$.

**Exercise**

Jogging on Mt. Hood

What is the slope of the first segment?

Solution

What is the slope of the second segment?

Solution

What is the slope of the third segment?

Solution

Some important properties are demonstrated in  the exercise .

**Fact**

The Relationship Between Slope and Increase/Decrease

In a linear relationship, as the $x$-value increases (in other words as you read its graph from left to right):

-
-
-

These properties are summarized graphically in   .

## Finding Slope by Two Given Points

Several times in this section we computed a slope by drawing a slope triangle. That's not necessary if you already have coordinates for two points on a line. In fact, sometimes it's not practical to draw a slope triangle. (For instance if you only have specific information about two points that are too close together to draw a triangle, or if you cannot clearly see precise coordinates where you might start and stop your slope triangle.) Here we will show how to find a line's slope without drawing a slope triangle.

**Example**

Your neighbor planted a sapling from a local nursery in his front yard several years ago. Ever since then, it has been growing at a constant rate. By the end of the third year, the tree was $15\,\text{ft}$ tall. By the end of the sixth year, the tree was $27\,\text{ft}$ tall. What's the tree's rate of growth ( the slope)?

We *could* sketch a graph for this scenario, and include a slope triangle. If we did that, it would look like:

![A line through 3 years and 15 feet and 6 years and 27 feet, with a slope triangle of run 3 years and rise 12 feet.](/diagrams/algebra/slope-tree-height.svg)

By the slope triangle and    we have:

$$
\begin{aligned}\text{slope}=m& =\frac{\Delta y}{\Delta x} \\ & =\frac{12\,\text{ft}}{3\,\text{yr}} \\ & =4\frac{\text{ft}}{\text{yr}}\end{aligned}
$$

So the tree is growing at a rate of $4\,\text{ft}/$

But hold on. Did we really *need* this picture? The "rise" of 12 came from a subtraction of two $y$-values: $27-15$. And the "run" of 3 came from a subtraction of two $x$-values: $6-3$.

Here is a picture-free approach. We know that after $3\,\text{year}$, the height is $15\,\text{ft}$. As an ordered pair, that information gives us the point $(3,15)$ which we can label as $(\overset{x_1}{3},\overset{y_1}{15})$. Similarly, the background information tells us to consider $(6,27)$, which we label as $(\overset{x_2}{6},\overset{y_2}{27})$. Here, $x_1$ and $y_1$ represent the first point's $x$- and $y$-values, and $x_2$ and $y_2$ represent the second point's $x$- and $y$-values.

Now we can write an alternative to   :

$$
 \text{slope}=m=\frac{\Delta y}{\Delta x}=\frac{y_2-y_1}{x_2-x_1} 
$$

This is known as the *slope formula*. The following graphs help to understand why  this formula works. Basically, we are still using a slope triangle to calculate the slope.

*Understanding the slope formula*

**Warning**

It's important to use subscript instead of superscript in the slope equation, because $y^2$ means to take the number $y$ and square it. When we use $y_2$, we are saying there are at least two $y$-values in the conversation, and $y_2$ is the second of them.

The beauty of the  slope formula  is that to find a line's slope, we don't need to draw a slope triangle. Let's look at an example.

**Example**

A line passes the points $(-5,25)$ and $(4,-2)$. Find this line's slope.

If you are new to this formula, it may help to label each number before using the formula. The two given points are:

$$
 (\overset{x_1}{-5},\overset{y_1}{25}) \qquad (\overset{x_2}{4},\overset{y_2}{-2}) 
$$

Now apply the  slope formula :

$$
\begin{aligned}\text{slope}&=\frac{y_2-y_1}{x_2-x_1} \\ &=\frac{-2-25}{4-(-5)} \\ &=\frac{-27}{9} \\ &=-3\end{aligned}
$$

Note that we used parentheses when substituting negative numbers in $x_1$ and $y_1$. This is a good habit to protect yourself from making errors with subtraction and double negatives.

**Exercise**

##

**Exercise**

Have you memorized a formula for finding the slope between two points using their coordinates?

**Exercise**

What is an important thing to do with slope to make it more meaningful in an application problem?

**Exercise**

Drawing a slope triangle can be helpful to think about slope. But what might happen that could make it impractical to draw a slope triangle?

##

## Theorem (slope between two points)

For distinct points $(x_1,y_1)$ and $(x_2,y_2)$ with $x_1\neq x_2$, the slope of the line through them is $m=\dfrac{y_2-y_1}{x_2-x_1}$. A vertical line has undefined slope, and a horizontal line has slope 0.

## Proof

Slope measures vertical change per unit horizontal change. Similar triangles on the line give the same ratio for any two pairs of points, so the quotient is independent of the pair chosen and defines the line's steepness. When $x_1=x_2$ the denominator vanishes, so no finite ratio exists.

## Worked example

Find the slope through $(1,2)$ and $(4,11)$.

**Step 1.** $y_2-y_1=11-2=9$.

**Step 2.** $x_2-x_1=4-1=3$.

**Step 3.** $m=9/3=3$.

**Answer.** $m=3$.

**Check.** From $(1,2)$, moving right 3 and up 9 returns to $(4,11)$, a rise of 3 per unit run.

### Common mistake

Subtracting in inconsistent order, such as $y_2-y_1$ over $x_1-x_2$, which flips the sign of the slope.
