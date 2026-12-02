> Content sourced from [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Algebraic Properties and Simplifying Expressions

If we have two apples and *then* add three more, we have five apples. That result is the same as if we'd started with three apples and *then* added two more. This is a feature of numbers and arithmetic that we will formalize in this section, along with a few other features. Understanding these well will help us solve more equations later.

## Identities and Inverses

We start with some definitions. The number 0 is called the *additive identity*. It has this name because  adding 0 to a number does not change that number's "identity".  If you were playing a "game" where you needed to add something to $x$, but you  didn't want to change the value, then you would add 0:

$$
 x+0=x 
$$

Adding the additive identity to a number does not change that number.

If the sum of two numbers is the additive identity (0) then those two numbers  are called *additive inverses* of each other.  Imagine playing a game where you have a number like 2, and you need to add something  to it to get 0. You would add $-2$:

$$
 2+(-2)=0 
$$

It works the other way too when starting with a negative number. Now imagine starting with $-3$ and you need to add something to that to get 0. You would add 3:

$$
 -3+3=0 
$$

The additive inverse of a number is that same number with the opposite sign. And what makes that pair of numbers special is that they add to 0.

We also have the special number 1, which is the *multiplicative identity*.  The special feature being highlighted is that when you multiply a number by 1,  it does not change that number's "identity". Once again, imagine you are playing a game  where your job is to multiply $x$ by something, but you actually do not want to change the number's value. Then you would multiply by 1:

$$
 x\cdot1=x 
$$

If the product of two numbers is the multiplicative identity (1) then those two numbers  are called *multiplicative inverses* of each other.  Strategically, what would you multiply 2 by to get 1?  You could use the fraction $\frac12$:

$$
 2\cdot\frac12=1 
$$

Or what if you started with a more "complicated" number like $-\frac{2}{3}$? What could you multiply that by to get 1? We would use $-\frac{3}{2}$ so that the negative signs cancel, and the product would be $\frac{6}{6}$ which reduces to 1:

$$
 -\frac{2}{3}\cdot\left(-\frac{3}{2}\right)=1 
$$

Notice what happens with the numerator and denominator swapping places. The multiplicative inverse of a number is also called its *reciprocal*.

**Exercise**

Matching Vocabulary

Match each concept with the corresponding vocabulary term.

**Exercise**

Matching Identities and Inverses

Match each description of a number on the left with a number on the right.

## Algebraic Properties

### Commutative Property

To find the area of a rectangle, multiply the length by the width. Does the result change if we multiply the width by the length?

![Two rectangles of twelve unit squares, one three wide and four tall, the other four wide and three tall.](/diagrams/algebra/distributive-rectangles.svg)

We can see that $3\cdot4=4\cdot3$. If we write the length of a rectangle as $\ell$ and the width as $w$, we can write $\ell w=w\ell$. The fact that we can reverse the order of multiplication is known as the *commutative property of multiplication*. There is a similar property for addition, which you can see in the equation $1+2=2+1$. It's called the *commutative property of addition*.  However, subtraction and division do not have the commutative property, because for example $2-1\ne1-2$ and $\frac{4}{2}\ne\frac{2}{4}$.

### Associative Property

Instead of a rectangle, consider a 3D rectangular prism with depth $d=3\,\text{cm}$, width $w=4\,\text{cm}$, and height $h=2\,\text{cm}$. To compute the volume of this prism, we multiply the depth, width, and height together. In the following figure, on the left side, we multiply the width and depth first, and then multiply the height. On the right side, we multiply the width and height first, and then multiply the depth. Either way, the final result is the same.

What this shows us is $(dw)h=d(wh)$. We haven't changed the order that the three variables are *written* left to right, but we are doing the actual multiplication in a different order. The order of operations requires multiplication inside the parentheses to happen first. This feature of numbers is known as the *associative property of multiplication*. There is a similar property for addition, which you can see in the equation $(1+2)+3=1+(2+3)$. Note again that the left-to-right order that the numbers are written is the same on either side. But the grouping symbols get us to actually do the addition in a different order. This property is called the *associative property of addition*.  Subtraction and division do not have an associative property, because for example $(3-2)-1\ne3-(2-1)$ and $(2\div2)\div2\neq2\div(2\div2)$.

### Distributive Property

The final property we'll explore is called the *distributive property*, which involves both multiplication and addition (or subtraction). To understand this property, consider what happens if we take 3 bags, and each bag contains one apple and one pear. We have the same total amount of fruit as if we'd taken a bag with 3 apples and another bag with 3 pears. Algebraically:

$$
\begin{aligned}&\text{3 bags, each with 1 apple and 1 pear}&&3(a+p) \\ &=(\text{bag with 3 apples})+(\text{bag with 3 pears})&&=3a+3p\end{aligned}
$$

It helps to think of this as "distributing" the 3 to the $a$ and the $p$.

The distributive property also works with multiplication on the other side, and with subtraction:

$$
 (a+p)\cdot3 =a\cdot3+p\cdot3\qquad 3(a-p)=3a-3p\qquad (a-p)\cdot3 =a\cdot3-p\cdot3 
$$

although the apples and pears metaphor may be harder to make sense of.

And the distributive property works with division too, when there is only one term in the denominator:

$$
 \frac{a+p}{3}=\frac{a}{3}+\frac{p}{3} 
$$

### Summary of Algebraic Properties

Algebraic Properties

- $a\cdot b=b\cdot a$
- $a\cdot(b\cdot c)=(a\cdot b)\cdot c$
- $a+b=b+a$
- $a+(b+c)=(a+b)+c$
- $$
\begin{aligned} a(b+c) &=ab+ac&\qquad a(b-c) &= ab-ac\\ (b+c)a &=ba+ca&\qquad (b-c)a &=ba-ca\\ \frac{b+c}{a} &=\frac{b}{a}+\frac{c}{a}&\qquad\frac{b-c}{a} &=\frac{b}{a}-\frac{c}{a}\\ \end{aligned}
$$

  (The last two versions require $a\neq0$.)

Practice these properties in the following exercises.

**Exercise**

Matching Vocabulary

Match each concept with the corresponding vocabulary term.

**Exercise**

Matching Properties to Examples

Match each algebra property with an example.

**Exercise**

Use the commutative property of multiplication to write an equivalent expression to .

Solution

Use the associative property of multiplication to write an equivalent expression to .

Solution

Use the commutative property of addition to write an equivalent expression to .

Solution

Use the associative property of addition to write an equivalent expression to .

Solution

Use the distributive property to write an equivalent expression to  that has no grouping symbols.

Solution

## Applying the Commutative, Associative, and Distributive Properties

One way we use the commutative, associative, and distributive properties is to simplify  algebra expressions.

### Like Terms

For example, how we treat like terms (see  the section ) is actually putting these algebra properties into practice. We combine like terms when we take an expression like $2a+3a$ and write the result as $5a$. The drawn-out formal process actually looks like this:

$$
\begin{aligned}2a+3a &= (2+3)a &&\text{distributive property} \\ &=5a&&\text{do the addition}\end{aligned}
$$

So combining like terms is actually making use of the distributive property. In practice, it's better for you to do this the fast way. But you can grow you understanding and appreciation for algebra if you see how the above steps break things down with one official algebra property at a time.

**Exercise**

$6c+12c-5c$

Solution

$-5q^2-3q^2$

Solution

$x-5y+4x$

Solution

$2x-3y+4z$

Solution

The expression $2x-3y+4z$ cannot be simplified as there are no like terms.

### Adding Expressions

Consider adding an expression like $4x+5$ to an expression like $3x+7$:

$$
 (4x+5)+(3x+7) 
$$

Can we simplify this? It's great if you already see that the parentheses in this case can be removed and it would not change the outcome:

$$
 4x+5+3x+7 
$$

And then using what you know about like terms, you could conclude that this is $7x+12$.

Several steps that are described above are sweeping things under the rug, taking multiple steps at once without really justifying why that is legal. Why exactly is it OK to just ignore those parentheses? Why is it ok to add $4x$ and $3x$ when they are separated with the 5 in between? With the algebra properties, we can cleanly justify why $(4x+5)+(3x+7)$ simplifies to $7x+12$, explaining one step at a time.

$$
\begin{aligned}&\highlight{(4x+5)}+\Big(\highlight{3x}+\highlight{7}\Big) \\ &=\Big((4x+5)+3x\Big)+7 \\ &=(\highlight{(}4x+5\highlight{)}+3x)+7 \\ &=(4x+(5+3x))+7 \\ &=(4x+(\highlight{5}+\highlight{3x}))+7 \\ &=(4x+(3x+5))+7 \\ &=(4x+\highlight{(}3x+5\highlight{)})+7 \\ &=((4x+3x)+5)+7 \\ &=(\highlight{(4x+3x)}+\highlight{5})+\highlight{7} \\ &=(4x+3x)+(5+7) \\ &=\highlight{(4x+3x)}+(5+7) \\ &=(4+3)x+(5+7) \\ &=7x+12\end{aligned}
$$

That was a lot to do! So it's worth repeating that it is good if you can more quickly simplify $(4x+5)+(3x+7)$ to $7x+12$. The above demonstrates how the algebra properties, one at a time, truly justify and validate that simplification.

**Exercise**

$(2x+3)+(4x+5)$

Solution

$(-5x+3)+(4x-7)$

Solution

## The Role of the Order of Operations

When simplifying an expression such as $3+4(5x+7)$, we need to respect the order of operations. Since the terms inside the parentheses are not like terms, there is nothing to simplify inside the parentheses. The next highest priority operation is multiplying the 4 by the $(5x+7)$. This must be done *before* anything happens with that 3 at the far left. It is wrong to write $3+4(5x+7)=\highlight{7}(5x+7)$, because that would mean we treated the addition as having higher priority than the multiplication. And that just plain violates the standard order of operations.

So the order of operations *alone* is not enough to simplify this expression. But the algebra properties let us rearrange things so that we can be productive. To simplify $3+4(5x+7)$, note that there is a place where we can apply the distributive property:

$$
\begin{aligned}3+4(5x+7)&=3+\Big(4(5x)+4(7)\Big) \\ &=3+(20x+28) \\ &=3+(28+20x) \\ &=(3+28)+20x \\ &=31+20x\end{aligned}
$$

**Exercise**

Algebra Steps to Simplify an Expression

Put the steps to simplify $5+9(2-3x)$ in the correct order. Use only one algebra property or arithmetic operation in each step. It's possible you should not use all of the steps provided here as options.

**Exercise**

$4-(3x-9)$

Solution

$9x+2(-2x+3)$

Solution

$5(x-9)+4(x+4)$

Solution

##

**Exercise**

Why is the number 1 called the "multiplicative identity"?

**Exercise**

Consider the expression $138+25+5$. According to the order of operations, you should add this from left to right, and start out by adding $(138+25)+5$.

Which property of algebra allows you to view this as equal to $138+(25+5)$? (Adding them that way is probably easier to do in your head.)

**Exercise**

Whenever you combine like terms, which algebraic property of numbers are you using?

##

### Common mistake

The factor outside multiplies each term inside, and missing one is the usual slip. 4(x + 3) becomes 4x + 12, not 4x + 3; with a negative factor the signs also change, as in −2(x − 5) = −2x + 10. Multiply every term and watch the signs.
