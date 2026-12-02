> Content sourced from [OpenStax Precalculus 2e](https://openstax.org/details/books/precalculus-2e) by Jay Abramson, CC BY-NC-SA 4.0

## 5.1 Angles

### Learning Objectives

In this section, you will:

- Draw angles in standard position.
- Convert between degrees and radians.
- Find coterminal angles.
- Find the length of a circular arc.
- Use linear and angular speed to describe motion on a circular path.

A golfer swings to hit a ball over a sand trap and onto the green. An airline pilot maneuvers a plane toward a narrow runway. A dress designer creates the latest fashion. What do they all have in common? They all work with angles, and so do all of us at one time or another. Sometimes we need to measure angles exactly with instruments. Other times we estimate them or judge them by eye. Either way, the proper angle can make the difference between success and failure in many undertakings. In this section, we will examine properties of angles.

### Drawing Angles in Standard Position

Properly defining an angle first requires that we define a ray. A ray consists of one point on a line and all points extending in one direction from that point. The first point is called the endpoint of the ray. We can refer to a specific ray by stating its endpoint and any other point on it. The ray in Figure 1 can be named as ray EF, or in symbol form $\overset{\rightarrow}{EF}.$

![A ray that begins at endpoint E, passes through point F and continues with an arrow.](/diagrams/precalculus/angles/fig-1-ray.svg)

An angle is the union of two rays having a common endpoint. The endpoint is called the vertex of the angle, and the two rays are the sides of the angle. The angle in Figure 2 is formed from $\overset{\rightarrow}{ED}$ and $\overset{\rightarrow}{EF}.$ Angles can be named using a point on each ray and the vertex, such as angle *DEF*, or in symbol form $\text{∠}DEF.$

![Two rays ED and EF that share endpoint E, forming angle DEF.](/diagrams/precalculus/angles/fig-2-angle-def.svg)

Greek letters are often used as variables for the measure of an angle. Table 1 is a list of Greek letters commonly used to represent angles, and a sample angle is shown in Figure 3.

|  |  |  |  |  |
|----|----|----|----|----|
| $\theta$ | $\varphi\text{or}\phi$ | $\alpha$ | $\beta$ | $\gamma$ |
| theta | phi | alpha | beta | gamma |

Table 1

![An angle with two rays and the angle measure marked theta.](/diagrams/precalculus/angles/fig-3-theta.svg)

Angle creation is a dynamic process. We start with two rays lying on top of one another. We leave one fixed in place, and rotate the other. The fixed ray is the initial side**,** and the rotated ray is the terminal side. In order to identify the different sides, we indicate the rotation with a small arc and arrow close to the vertex as in Figure 4.

![An angle with its initial side, its terminal side and its vertex labelled, and an arrow showing the rotation.](/diagrams/precalculus/angles/fig-4-sides.svg)

As we discussed at the beginning of the section, there are many applications for angles, but in order to use them correctly, we must be able to measure them. The measure of an angle is the amount of rotation from the initial side to the terminal side. Probably the most familiar unit of angle measurement is the degree. One degree is $\frac{1}{360}$ of a circular rotation, so a complete circular rotation contains 360 degrees. An angle measured in degrees should always include the unit “degrees” after the number, or include the degree symbol °. For example, 90 degrees = 90°.

To formalize our work, we will begin by drawing angles on an *x*-*y* coordinate plane. Angles can occur in any position on the coordinate plane, but for the purpose of comparison, the convention is to illustrate them in the same position whenever possible. An angle is in standard position if its vertex is located at the origin, and its initial side extends along the positive *x*-axis. See Figure 5.

![An angle in standard position, with its vertex at the origin and its initial side along the positive x axis.](/diagrams/precalculus/angles/fig-5-standard-position.svg)

If the angle is measured in a counterclockwise direction from the initial side to the terminal side, the angle is said to be a positive angle. If the angle is measured in a clockwise direction, the angle is said to be a negative angle.

Drawing an angle in standard position always starts the same way, draw the initial side along the positive *x*-axis. To place the terminal side of the angle, we must calculate the fraction of a full rotation the angle represents. We do that by dividing the angle measure in degrees by 360°. For example, to draw a 90° angle, we calculate that $\frac{90{^\circ}}{360{^\circ}} = \frac{1}{4}.$ So, the terminal side will be one-fourth of the way around the circle, moving counterclockwise from the positive *x*-axis. To draw a 360° angle, we calculate that $\frac{360{^\circ}}{360{^\circ}} = 1.$ So the terminal side will be 1 complete rotation around the circle, moving counterclockwise from the positive *x*-axis. In this case, the initial side and the terminal side overlap. See Figure 6.

![A 90 degree angle and a 360 degree angle, each with its initial and terminal sides labelled.](/diagrams/precalculus/angles/fig-6-90-360.svg)

Since we define an angle in standard position by its initial side, we have a special type of angle whose terminal side lies on an axis, a **quadrantal angle**. This type of angle can have a measure of 0°, 90°, 180°, 270° or 360°. See Figure 7.

![Four angles of 0, 90, 180 and 270 degrees, whose terminal sides lie along the axes.](/diagrams/precalculus/angles/fig-7-quadrantal.svg)

### Quadrantal Angles

Quadrantal angles are angles in standard position whose terminal side lies on an axis, including 0°, 90°, 180°, 270°, or 360°.

### How To

**Given an angle measure in degrees, draw the angle in standard position.**

1.  Express the angle measure as a fraction of 360°.
2.  Reduce the fraction to simplest form.
3.  Draw an angle that contains that same fraction of the circle, beginning on the positive *x*-axis and moving counterclockwise for positive angles and clockwise for negative angles.

### Example 1

#### Drawing an Angle in Standard Position Measured in Degrees

1.  (a) Sketch an angle of 30° in standard position.
2.  (b) Sketch an angle of −135° in standard position.

#### Solution

1.  (a) Divide the angle measure by 360°.
    ``` math
    \frac{30{^\circ}}{360{^\circ}} = \frac{1}{12}
    ```

    To rewrite the fraction in a more familiar fraction, we can recognize that

    ``` math
    \frac{1}{12} = \frac{1}{3}\left( \frac{1}{4} \right)
    ```

    One-twelfth equals one-third of a quarter, so by dividing a quarter rotation into thirds, we can sketch a line at 30° as in Figure 8.

    ![An angle of 30 degrees in standard position.](/diagrams/precalculus/angles/fig-8-30-degrees.svg)

2.  (b) Divide the angle measure by 360°.
    ``` math
    \frac{- 135{^\circ}}{360{^\circ}} = - \frac{3}{8}
    ```

    In this case, we can recognize that

    ``` math
    - \frac{3}{8} = - \frac{3}{2}\left( \frac{1}{4} \right)
    ```

    Negative three-eighths is one and one-half times a quarter, so we place a line by moving clockwise one full quarter and one-half of another quarter, as in Figure 9.

    ![An angle of negative 135 degrees, drawn clockwise into the third quadrant.](/diagrams/precalculus/angles/fig-9-negative-135.svg)

### Try It \#1

Show an angle of 240° on a circle in standard position.

### Converting Between Degrees and Radians

Dividing a circle into 360 parts is an arbitrary choice, although it creates the familiar degree measurement. We may choose other ways to divide a circle. To find another unit, think of the process of drawing a circle. Imagine that you stop before the circle is completed. The portion that you drew is referred to as an arc. An arc may be a portion of a full circle, a full circle, or more than a full circle, represented by more than one full rotation. The length of the arc around an entire circle is called the circumference of that circle.

The circumference of a circle is $C = 2\pi r.$ If we divide both sides of this equation by $r,$ we create the ratio of the circumference to the radius, which is always $2\pi$ regardless of the length of the radius. So the circumference of any circle is $2\pi \approx 6.28$ times the length of the radius. That means that if we took a string as long as the radius and used it to measure consecutive lengths around the circumference, there would be room for six full string-lengths and a little more than a quarter of a seventh, as shown in Figure 10.

![Six radius lengths laid end to end around a circle, with a short remainder: the circumference is a little more than six radii.](/diagrams/precalculus/angles/fig-10-radians-around-circle.svg)

This brings us to our new angle measure. One radian is the measure of a central angle of a circle that intercepts an arc equal in length to the radius of that circle. A central angle is an angle formed at the center of a circle by two radii. Because the total circumference equals $2\pi$ times the radius, a full circular rotation is $2\pi$ radians. So

$$
\begin{array}{l}
\begin{array}{l}
 \\
{2\pi\text{~radians} = 360^{\circ}}
\end{array} \\
{\pi\text{~radians} = \frac{360^{\circ}}{2} = 180^{\circ}} \\
{ 1\text{~radian} = \frac{180^{\circ}}{\pi} \approx 57.3^{\circ}}
\end{array}
$$

See Figure 11. Note that when an angle is described without a specific unit, it refers to radian measure. For example, an angle measure of 3 indicates 3 radians. In fact, radian measure is dimensionless, since it is the quotient of a length (circumference) divided by a length (radius) and the length units cancel out.

![A circle with a central angle t. The intercepted arc is highlighted, and its length equals the radius r.](/diagrams/precalculus/angles/fig-11-one-radian.svg)

#### Relating Arc Lengths to Radius

An arc length $s$ is the length of the curve along the arc. Just as the full circumference of a circle always has a constant ratio to the radius, the arc length produced by any given angle also has a constant relation to the radius, regardless of the length of the radius.

This ratio, called the radian measure, is the same regardless of the radius of the circle, it depends only on the angle. This property allows us to define a measure of any angle as the ratio of the arc length $s$ to the radius $r.$ See Figure 12.

$$
\begin{array}{l}
{s = r\theta} \\
{\theta = \frac{s}{r}}
\end{array}
$$

If $s = r,$ then $\theta = \frac{r}{r} = \text{~1~radian}\text{.}$

![Three circles. In the first the arc length s equals the radius r, in the second s equals 2r, and in the third a full revolution is about 6.28 radii.](/diagrams/precalculus/angles/fig-12-arc-lengths.svg)

To elaborate on this idea, consider two circles, one with radius 2 and the other with radius 3. Recall the circumference of a circle is $C = 2\pi r,$ where $r$ is the radius. The smaller circle then has circumference $2\pi(2) = 4\pi$ and the larger has circumference $2\pi(3) = 6\pi.$ Now we draw a 45° angle on the two circles, as in Figure 13.

![Two circles of different radii, each with a 45 degree central angle. The smaller arc is pi over 2 and the larger is 3 pi over 4.](/diagrams/precalculus/angles/fig-13-two-circles.svg)

Notice what happens if we find the ratio of the arc length divided by the radius of the circle.

$$
\begin{matrix}
{\text{Smaller~circle:~}\frac{\frac{1}{2}\pi}{2} = \frac{1}{4}\pi} \\
{\text{~~Larger~circle:~}\frac{\frac{3}{4}\pi}{3} = \frac{1}{4}\pi}
\end{matrix}
$$

Since both ratios are $\frac{1}{4}\pi,$ the angle measures of both circles are the same, even though the arc length and radius differ.

### Radians

One radian is the measure of the central angle of a circle such that the length of the arc between the initial side and the terminal side is equal to the radius of the circle. A full revolution (360°) equals $2\pi$ radians. A half revolution (180°) is equivalent to $\pi$ radians.

The radian measure of an angle is the ratio of the length of the arc subtended by the angle to the radius of the circle. In other words, if $s$ is the length of an arc of a circle, and $r$ is the radius of the circle, then the central angle containing that arc measures $\frac{s}{r}$ radians. In a circle of radius 1, the radian measure corresponds to the length of the arc.

### Q&A

**A measure of 1 radian looks to be about 60°. Is that correct?**

*Yes. It is approximately 57.3°. Because $2\pi$ radians equals 360°, 1 radian equals $\frac{360{^\circ}}{2\pi} \approx 57.3{^\circ}.$*

#### Using Radians

Because radian measure is the ratio of two lengths, it is a unitless measure. For example, in Figure 12, suppose the radius were 2 inches and the distance along the arc were also 2 inches. When we calculate the radian measure of the angle, the “inches” cancel, and we have a result without units. Therefore, it is not necessary to write the label “radians” after a radian measure, and if we see an angle that is not labeled with “degrees” or the degree symbol, we can assume that it is a radian measure.

Considering the most basic case, the unit circle (a circle with radius 1), we know that 1 rotation equals 360 degrees, 360°. We can also track one rotation around a circle by finding the circumference, $C = 2\pi r,$ and for the unit circle $ C = 2\pi.$ These two different ways to rotate around a circle give us a way to convert from degrees to radians.

$$
\begin{array}{lll}
{1\text{~rotation~} = 360{^\circ}} & {= 2\pi} & \text{radians} \\
{\frac{1}{2}\text{~rotation} = 180{^\circ}} & {= \pi} & \text{radians} \\
{\frac{1}{4}\text{~rotation} = 90{^\circ}} & {= \frac{\pi}{2}} & \text{radians}
\end{array}
$$

#### Identifying Special Angles Measured in Radians

In addition to knowing the measurements in degrees and radians of a quarter revolution, a half revolution, and a full revolution, there are other frequently encountered angles in one revolution of a circle with which we should be familiar. It is common to encounter multiples of 30, 45, 60, and 90 degrees. These values are shown in Figure 14. Memorizing these angles will be very useful as we study the properties associated with angles.

![A circle labelled with the commonly encountered angles in degrees, from 0 through 90 to 330.](/diagrams/precalculus/angles/fig-14-degrees.svg)

Now, we can list the corresponding radian values for the common measures of a circle corresponding to those listed in Figure 14, which are shown in Figure 15. Be sure you can verify each of these measures.

![The same circle labelled with the equivalent angles in radians, from 0 through pi over 2 to eleven pi over 6.](/diagrams/precalculus/angles/fig-15-radians.svg)

### Example 2

#### Finding a Radian Measure

Find the radian measure of one-third of a full rotation.

#### Solution

For any circle, the arc length along such a rotation would be one-third of the circumference. We know that

$$
1\text{~rotation} = 2\pi r
$$

So,

$$
\begin{array}{l}
 \\
\begin{array}{l}
{s = \frac{1}{3}(2\pi r)} \\
{ = \frac{2\pi r}{3}}
\end{array}
\end{array}
$$

The radian measure would be the arc length divided by the radius.

$$
\begin{array}{l}
\begin{array}{l}
\begin{array}{l}
\text{radian~measure} \\
{ = \frac{\frac{2\pi r}{3}}{r}} \\
{ = \frac{2\pi r}{3r}}
\end{array} \\
{ = \frac{2\pi}{3}}
\end{array} \\
\text{~~~~~~~~~~~~~~~~~~~~~~~~} \\
\text{~~~~~~~~~~~~~~~~~~~~~~}
\end{array}
$$

### Try It \#2

Find the radian measure of three-fourths of a full rotation.

#### Converting between Radians and Degrees

Because degrees and radians both measure angles, we need to be able to convert between them. We can easily do so using a proportion.

$$
\frac{\theta}{180} = \frac{\theta^{R}}{\pi}
$$

This proportion shows that the measure of angle $\theta$ in degrees divided by 180 equals the measure of angle $\theta$ in radians divided by $\pi\text{.\,}$ Or, phrased another way, degrees is to 180 as radians is to $\pi.$

$$
\frac{\text{Degrees}}{180} = \frac{\text{Radians}}{\pi}
$$

### Converting between Radians and Degrees

To convert between degrees and radians, use the proportion

$$
\frac{\theta}{180} = \frac{\theta^{R}}{\pi}
$$

### Example 3

#### Converting Radians to Degrees

Convert each radian measure to degrees.

1.  (a) $\frac{\pi}{6}$
2.  (b) 3

#### Solution

Because we are given radians and we want degrees, we should set up a proportion and solve it.

1.  (a) We use the proportion, substituting the given information.
    ``` math
    \begin{array}{l}
    \begin{array}{l}
     \\
    {\frac{\theta}{180} = \frac{\theta^{R}}{\pi}}
    \end{array} \\
    {\frac{\theta}{180} = \frac{\frac{\pi}{6}}{\pi}} \\
    {\text{~~~~~}\theta = \frac{180}{6}} \\
    {\text{~~~~~}\theta = 30^{\circ}}
    \end{array}
    ```
2.  (b) We use the proportion, substituting the given information.
    ``` math
    \begin{array}{l}
    \begin{array}{l}
     \\
    {\frac{\theta}{180} = \frac{\theta^{R}}{\pi}}
    \end{array} \\
    {\frac{\theta}{180} = \frac{3}{\pi}} \\
    {\text{~~~~~}\theta = \frac{3(180)}{\pi}} \\
    {\text{~~~~~}\theta \approx 172^{\circ}}
    \end{array}
    ```

### Try It \#3

Convert $- \frac{3\pi}{4}$ radians to degrees.

### Example 4

#### Converting Degrees to Radians

Convert 15 degrees to radians.

#### Solution

In this example, we start with degrees and want radians, so we again set up a proportion and solve it, but we substitute the given information into a different part of the proportion.

$$
\begin{matrix}
\begin{array}{l}
 \\
{\frac{\theta}{180} = \frac{\theta^{R}}{\pi}}
\end{array} \\
{\frac{15}{180} = \frac{\theta^{R}}{\pi}} \\
{\frac{15\pi}{180} = \theta^{R}} \\
{\frac{\pi}{12} = \theta^{R}}
\end{matrix}
$$

#### Analysis

Another way to think about this problem is by remembering that $30^{\circ} = \frac{\pi}{6}.$ Because $15^{\circ} = \frac{1}{2}\left( 30^{\circ} \right),$ we can find that $\frac{1}{2}\left( \frac{\pi}{6} \right)$ is $\frac{\pi}{12}.$

### Try It \#4

Convert 126° to radians.

### Finding Coterminal Angles

Converting between degrees and radians can make working with angles easier in some applications. For other applications, we may need another type of conversion. Negative angles and angles greater than a full revolution are more awkward to work with than those in the range of 0° to 360°, or 0 to $2\pi.$ It would be convenient to replace those out-of-range angles with a corresponding angle within the range of a single revolution.

It is possible for more than one angle to have the same terminal side. Look at Figure 16. The angle of 140° is a positive angle, measured counterclockwise. The angle of –220° is a negative angle, measured clockwise. But both angles have the same terminal side. If two angles in standard position have the same terminal side, they are coterminal angles. Every angle greater than 360° or less than 0° is coterminal with an angle between 0° and 360°, and it is often more convenient to find the coterminal angle within the range of 0° to 360° than to work with an angle that is outside that range.

![A 140 degree angle and a negative 220 degree angle, coterminal.](/diagrams/precalculus/angles/fig-16-coterminal-140.svg)

Any angle has infinitely many coterminal angles because each time we add 360° to that angle or subtract 360° from it, the resulting value has a terminal side in the same location. For example, 100° and 460° are coterminal for this reason, as is −260°. Recognizing that any angle has infinitely many coterminal angles explains the repetitive shape in the graphs of trigonometric functions.

An angle’s reference angle is the measure of the smallest, positive, acute angle $t'$ formed by the terminal side of the angle $t$ and the horizontal axis. Thus positive reference angles have terminal sides that lie in the first quadrant and can be used as models for angles in other quadrants. See Figure 17 for examples of reference angles for angles in different quadrants.

![The angle t in quadrant one, pi minus t in quadrant two, t minus pi in quadrant three and two pi minus t in quadrant four.](/diagrams/precalculus/angles/fig-17-reference-angles.svg)

### Coterminal and Reference Angles

Coterminal angles are two angles in standard position that have the same terminal side.

An angle’s reference angle is the size of the smallest acute angle, $t',$ formed by the terminal side of the angle $t$ and the horizontal axis.

### How To

**Given an angle greater than 360°, find a coterminal angle between 0° and 360°.**

1.  Subtract 360° from the given angle.
2.  If the result is still greater than 360°, subtract 360° again till the result is between 0° and 360°.
3.  The resulting angle is coterminal with the original angle.

### Example 5

#### Finding an Angle Coterminal with an Angle of Measure Greater Than 360°

Find the least positive angle $\theta$ that is coterminal with an angle measuring 800°, where $0{^\circ} \leq \theta < 360{^\circ}.$

#### Solution

An angle with measure 800° is coterminal with an angle with measure 800 − 360 = 440°, but 440° is still greater than 360°, so we subtract 360° again to find another coterminal angle: 440 − 360 = 80°.

The angle $\theta = 80{^\circ}$ is coterminal with 800°. To put it another way, 800° equals 80° plus two full rotations, as shown in Figure 18.

![An 80 degree angle and an 800 degree angle, which is two full turns plus 80 degrees.](/diagrams/precalculus/angles/fig-18-coterminal-800.svg)

### Try It \#5

Find an angle $\alpha$ that is coterminal with an angle measuring 870°, where $0{^\circ} \leq \alpha < 360{^\circ}.$

### How To

**Given an angle with measure less than 0°, find a coterminal angle having a measure between 0° and 360°.**

1.  Add 360° to the given angle.
2.  If the result is still less than 0°, add 360° again until the result is between 0° and 360°.
3.  The resulting angle is coterminal with the original angle.

### Example 6

#### Finding an Angle Coterminal with an Angle Measuring Less Than 0°

Show the angle with measure −45° on a circle and find a positive coterminal angle $\alpha$ such that 0° ≤ *α* \< 360°.

#### Solution

Since 45° is half of 90°, we can start at the positive horizontal axis and measure clockwise half of a 90° angle.

Because we can find coterminal angles by adding or subtracting a full rotation of 360°, we can find a positive coterminal angle here by adding 360°:

$$
- 45{^\circ} + 360{^\circ} = 315{^\circ}
$$

We can then show the angle on a circle, as in Figure 19.

![A 315 degree angle and a negative 45 degree angle, coterminal.](/diagrams/precalculus/angles/fig-19-coterminal-315.svg)

### Try It \#6

Find an angle $\beta$ that is coterminal with an angle measuring −300° such that $0{^\circ} \leq \beta < 360{^\circ}.$

#### Finding Coterminal Angles Measured in Radians

We can find coterminal angles measured in radians in much the same way as we have found them using degrees. In both cases, we find coterminal angles by adding or subtracting one or more full rotations.

### How To

**Given an angle greater than** $2\pi,$ **find a coterminal angle between 0 and** $2\pi.$

1.  Subtract $2\pi$ from the given angle.
2.  If the result is still greater than $2\pi,$ subtract $2\pi$ again until the result is between 0 and $2\pi.$
3.  The resulting angle is coterminal with the original angle.

### Example 7

#### Finding Coterminal Angles Using Radians

Find an angle $\beta$ that is coterminal with $\frac{19\pi}{4},$ where $0 \leq \beta < 2\pi.$

#### Solution

When working in degrees, we found coterminal angles by adding or subtracting 360 degrees, a full rotation. Likewise, in radians, we can find coterminal angles by adding or subtracting full rotations of $ 2\pi$ radians:

$$
\begin{array}{l}
{\frac{19\pi}{4} - 2\pi = \frac{19\pi}{4} - \frac{8\pi}{4}} \\
{ = \frac{11\pi}{4}}
\end{array}
$$

The angle $\frac{11\pi}{4}$ is coterminal, but not less than $2\pi,$ so we subtract another rotation:

$$
\begin{array}{l}
{\frac{11\pi}{4} - 2\pi = \frac{11\pi}{4} - \frac{8\pi}{4}} \\
{ = \frac{3\pi}{4}}
\end{array}
$$

The angle $\frac{3\pi}{4}$ is coterminal with $\frac{19\pi}{4},$ as shown in Figure 20.

![A three pi over four angle and a nineteen pi over four angle, which is two full turns plus three pi over four.](/diagrams/precalculus/angles/fig-20-coterminal-19pi4.svg)

### Try It \#7

Find an angle of measure $\theta$ that is coterminal with an angle of measure $- \frac{17\pi}{6}$ where $0 \leq \theta < 2\pi.$

### Determining the Length of an Arc

Recall that the radian measure $\theta$ of an angle was defined as the ratio of the arc length $s$ of a circular arc to the radius $r$ of the circle, $\theta = \frac{s}{r}.$ From this relationship, we can find arc length along a circle, given an angle.

### Arc Length on a Circle

In a circle of radius *r*, the length of an arc $s$ subtended by an angle with measure $\theta$ in radians, shown in Figure 21, is

$$
s = r\theta
$$

![A circle with radius r, central angle theta and intercepted arc s.](/diagrams/precalculus/angles/fig-21-arc-length.svg)

### How To

**Given a circle of radius** $r,$ **calculate the length** $s$ **of the arc subtended by a given angle of measure** $\theta.$

1.  If necessary, convert $\theta$ to radians.
2.  Multiply the radius $r$ by the radian measure of $\theta:s = r\theta.$

### Example 8

#### Finding the Length of an Arc

Assume the orbit of Mercury around the sun is a perfect circle. Mercury is approximately 36 million miles from the sun.

1.  (a) In one Earth day, Mercury completes 0.0114 of its total revolution. How many miles does it travel in one day?
2.  (b) Use your answer from part (a) to determine the radian measure for Mercury’s movement in one Earth day.

#### Solution

1.  (a)Let’s begin by finding the circumference of Mercury’s orbit.
    ``` math
    \begin{array}{l}
    {C = 2\pi r} \\
    { = 2\pi(36\text{~million~miles})} \\
    { \approx 226\text{~million~miles}}
    \end{array}
    ```

    Since Mercury completes 0.0114 of its total revolution in one Earth day, we can now find the distance traveled:

    ``` math
    (0.0114)226\text{~million~miles~=~2}\text{.58~million~miles}
    ```

2.  (b) Now, we convert to radians:
    ``` math
    \begin{array}{l}
    \text{radian} \\
    { = \frac{\text{arclength}}{\text{radius}}} \\
    { = \frac{2.\text{58~million~miles}}{36\text{~million~miles}}} \\
    { = 0.0717}
    \end{array}
    ```

### Try It \#8

Find the arc length along a circle of radius 10 units subtended by an angle of 215°.

### Finding the Area of a Sector of a Circle

In addition to arc length, we can also use angles to find the area of a sector of a circle. A sector is a region of a circle bounded by two radii and the intercepted arc, like a slice of pizza or pie. Recall that the area of a circle with radius $r$ can be found using the formula $A = \pi r^{2}.$ If the two radii form an angle of $\theta,$ measured in radians, then $\frac{\theta}{2\pi}$ is the ratio of the angle measure to the measure of a full rotation and is also, therefore, the ratio of the area of the sector to the area of the circle. Thus, the area of a sector is the fraction $\frac{\theta}{2\pi}$ multiplied by the entire area. (Always remember that this formula only applies if $\theta$ is in radians.)

$$
\begin{array}{l}
\text{Area~of~sector} \\
{ = \left( \frac{\theta}{2\pi} \right)\pi r^{2}} \\
{ = \frac{\theta\pi r^{2}}{2\pi}} \\
{ = \frac{1}{2}\theta r^{2}}
\end{array}
$$

### Area of a Sector

The area of a sector of a circle with radius $r$ subtended by an angle $\theta,$ measured in radians, is

$$
A = \frac{1}{2}\theta r^{2}
$$

See Figure 22.

![A shaded sector of a circle with radius r and central angle theta.](/diagrams/precalculus/angles/fig-22-sector-area.svg)

### How To

**Given a circle of radius $r,$ find the area of a sector defined by a given angle $\theta.$**

1.  If necessary, convert $\theta$ to radians.
2.  Multiply half the radian measure of $\theta$ by the square of the radius $r: A = \frac{1}{2}\theta r^{2}.$

### Example 9

#### Finding the Area of a Sector

An automatic lawn sprinkler sprays a distance of 20 feet while rotating 30 degrees, as shown in Figure 23. What is the area of the sector of grass the sprinkler waters?

![A sprinkler at the vertex of a 30 degree angle whose sides are 20 feet long.](/diagrams/precalculus/angles/fig-23-sprinkler.svg)

#### Solution

First, we need to convert the angle measure into radians. Because 30 degrees is one of our special angles, we already know the equivalent radian measure, but we can also convert:

$$
\begin{array}{l}
{30\text{~degrees} = 30 \cdot \frac{\pi}{180}} \\
{ = \frac{\pi}{6}\text{~radians}}
\end{array}
$$

The area of the sector is then

$$
\begin{array}{l}
{\text{Area~=~}\frac{1}{2}\left( \frac{\pi}{6} \right){(20)}^{2}} \\
{\text{~~~~~~~~} \approx 104.72}
\end{array}
$$

So the area is about $104.72\text{~ft}^{2}.$

### Try It \#9

In central pivot irrigation, a large irrigation pipe on wheels rotates around a center point. A farmer has a central pivot system with a radius of 400 meters. If water restrictions only allow her to water 150 thousand square meters a day, what angle should she set the system to cover? Write the answer in radian measure to two decimal places.

### Use Linear and Angular Speed to Describe Motion on a Circular Path

In addition to finding the area of a sector, we can use angles to describe the speed of a moving object. An object traveling in a circular path has two types of speed. **Linear speed** is speed along a straight path and can be determined by the distance it moves along (its displacement) in a given time interval. For instance, if a wheel with radius 5 inches rotates once a second, a point on the edge of the wheel moves a distance equal to the circumference, or $10\pi$ inches, every second. So the linear speed of the point is $10\pi$ in./s. The equation for linear speed is as follows where $v$ is linear speed, $s$ is displacement, and $t$ is time.

$$
v = \frac{s}{t}
$$

**Angular speed** results from circular motion and can be determined by the angle through which a point rotates in a given time interval. In other words, angular speed is angular rotation per unit time. So, for instance, if a gear makes a full rotation every 4 seconds, we can calculate its angular speed as $\frac{360\text{~degrees}}{4\text{~seconds}} =$ 90 degrees per second. Angular speed can be given in radians per second, rotations per minute, or degrees per hour for example. The equation for angular speed is as follows, where $\omega$ (read as omega) is angular speed, $\theta$ is the angle traversed, and $ t$ is time.

$$
\omega = \frac{\theta}{t}
$$

Combining the definition of angular speed with the arc length equation, $s = r\theta,$ we can find a relationship between angular and linear speeds. The angular speed equation can be solved for $\theta,$ giving $\theta = \omega t.$ Substituting this into the arc length equation gives:

$$
\begin{array}{l}
{s = r\theta} \\
{ = r\omega t}
\end{array}
$$

Substituting this into the linear speed equation gives:

$$
\begin{array}{l}
\begin{array}{l}
 \\
{v = \frac{s}{t}}
\end{array} \\
{\text{~~} = \frac{r\omega t}{t}} \\
{\text{~~} = r\omega}
\end{array}
$$

### Angular and Linear Speed

As a point moves along a circle of radius $r,$ its angular speed, $\omega,$ is the angular rotation $\theta$ per unit time, $t.$

$$
\omega = \frac{\theta}{t}
$$

The linear speed, $v,$ of the point can be found as the distance traveled, arc length $s,$ per unit time, $t.$

$$
v = \frac{s}{t}
$$

When the angular speed is measured in radians per unit time, linear speed and angular speed are related by the equation

$$
v = r\omega
$$

This equation states that the angular speed in radians, $\omega,$ representing the amount of rotation occurring in a unit of time, can be multiplied by the radius $r$ to calculate the total arc length traveled in a unit of time, which is the definition of linear speed.

### How To

**Given the amount of angle rotation and the time elapsed, calculate the angular speed.**

1.  If necessary, convert the angle measure to radians.
2.  Divide the angle in radians by the number of time units elapsed: $\omega = \frac{\theta}{t}$.
3.  The resulting speed will be in radians per time unit.

Water wheels have been used for thousands of years to transfer the power of flowing water to other devices. The image below depicts the design of the the 3rd century Roman water wheel in Hierapolis, a city in what is now Turkey. Water turned the wheel, which in turn rotated a crank connected to two saws used to cut blocks. These design elements were used in water wheel applications throughout the world, and even provided the underlying principle for the steam engine, invented about 1500 years later.

### Example 10

#### Finding Angular Speed

A water wheel, shown in Figure 24, completes 1 rotation every 5 seconds. Find the angular speed in radians per second.

![An illustration of a Roman water wheel, turned by a stream, with buckets around its rim.](/diagrams/precalculus/angles/fig-24-water-wheel.png)

*Figure 24 (credit: OpenStax, CC BY-NC-SA 4.0)*

#### Solution

The wheel completes 1 rotation, or passes through an angle of $2\pi$ radians in 5 seconds, so the angular speed would be $\omega = \frac{2\pi}{5} \approx 1.257$ radians per second.

### Try It \#10

A vintage vinyl record is played on a turntable rotating clockwise at a rate of 45 rotations per minute. Find the angular speed in radians per second.

### How To

**Given the radius of a circle, an angle of rotation, and a length of elapsed time, determine the linear speed.**

1.  Convert the total rotation to radians if necessary.
2.  Divide the total rotation in radians by the elapsed time to find the angular speed: apply $\omega = \frac{\theta}{t}.$
3.  Multiply the angular speed by the length of the radius to find the linear speed, expressed in terms of the length unit used for the radius and the time unit used for the elapsed time: apply $v = r{\omega.}$

### Example 11

#### Finding a Linear Speed

A bicycle has wheels 28 inches in diameter. A tachometer determines the wheels are rotating at 180 RPM (revolutions per minute). Find the speed the bicycle is traveling down the road.

#### Solution

Here, we have an angular speed and need to find the corresponding linear speed, since the linear speed of the outside of the tires is the speed at which the bicycle travels down the road.

We begin by converting from rotations per minute to radians per minute. It can be helpful to utilize the units to make this conversion:

$$
180\frac{\text{rotations}}{\text{minute}} \cdot \frac{2\pi\text{radians}}{\text{rotation}} = 360\pi\frac{\text{radians}}{\text{minute}}
$$

Using the formula from above along with the radius of the wheels, we can find the linear speed:

$$
\begin{array}{l}
\begin{array}{l}
 \\
{v = (14\text{inches})\left( {360\pi\frac{\text{radians}}{\text{minute}}} \right)}
\end{array} \\
{ = 5040\pi\frac{\text{inches}}{\text{minute}}}
\end{array}
$$

Remember that radians are a unitless measure, so it is not necessary to include them.

Finally, we may wish to convert this linear speed into a more familiar measurement, like miles per hour.

$$
5040\pi\frac{\text{inches}}{\text{minute}} \cdot \frac{\text{1~}\text{feet}}{\text{12~}\text{inches}} \cdot \frac{\text{1~mile}}{\text{5280~}\text{feet}} \cdot \frac{\text{60~}\text{minutes}}{\text{1~hour}} \approx 14.99\text{miles~per~hour~(mph)}
$$

### Try It \#11

A satellite is rotating around Earth at 0.25 radians per hour at an altitude of 242 km above Earth. If the radius of Earth is 6378 kilometers, find the linear speed of the satellite in kilometers per hour.

## Theorem (Radian measure converts by $\pi$ radians $= 180^\circ$)

One full turn is $2\pi$ radians, so degrees and radians convert by multiplying by $\pi/180$ or $180/\pi$. Radian measure makes the derivative formulas $\frac{d}{dx}\sin x = \cos x$ true without a constant factor.

## Proof

The radian measure of an angle is the arc length it subtends on the unit circle, and the full circumference is $2\pi$, so a full turn is $2\pi$ radians. The conversion factor follows from proportionality. For the derivative, the limit $\lim_{h\to0}\frac{\sin h}{h} = 1$ holds only in radian measure, because the arc length $h$ and the chord $\sin h$ are asymptotically equal; in degrees the same limit is $\pi/180$.

## Worked example

Convert $135^\circ$ to radians and $5\pi/4$ to degrees.

**Step 1.** $135\cdot\pi/180 = 3\pi/4$.

**Step 2.** $5\pi/4\cdot180/\pi = 225$.

**Step 3.** Both angles lie in the second and third quadrants respectively, matching the sign of the coordinates.

**Answer.** $135^\circ = 3\pi/4$ and $5\pi/4 = 225^\circ$.

**Check.** $3/4$ of a half-turn is $135^\circ$, and $5/4$ of a half-turn exceeds a half-turn by $45^\circ$, giving $225^\circ$.

### Counterexample

Treating a radian value as degrees changes every trigonometric output. The expression $\sin(2)$ in radians is about $0.909$, whereas $\sin(2^\circ)$ is about $0.0349$. A calculator left in the wrong mode returns the second value, and any derivative or integral computed in degrees carries the spurious factor $\pi/180$.
