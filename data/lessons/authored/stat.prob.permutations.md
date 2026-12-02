# Counting ordered arrangements

A permutation counts arrangements of a chosen number of objects in which the order of those objects is part of the arrangement.

## Order matters

Two selections are different permutations when they contain the same objects in a different order. Choosing a president and a vice president from 6 candidates gives 30 ordered pairs, while choosing two delegates gives 15 unordered pairs. The factor of 2 between them is the two orders of one pair.

## The falling product

The number of ways to fill r ordered positions from n objects is \(n(n-1)\cdots(n-r+1)\), a product of r descending factors. Each factor counts the choices left once the earlier positions are filled. For 8 runners and 3 medals the product is \(8 \times 7 \times 6 = 336\).

## A worked count

A club of 12 members elects a chair, a secretary and a treasurer. The chair has 12 choices, the secretary 11 and the treasurer 10, so there are \(12 \times 11 \times 10 = 1320\) outcomes. A committee of three with no titles would give \(1320/6 = 220\), because each committee has \(3! = 6\) assignments to the roles.

Counting ordered arrangements is mostly a matter of deciding, before multiplying, whether two arrangements that swap objects count once or twice. That decision fixes whether the count is a permutation or a combination.

## Derivation of the counting formulas

An ordered arrangement of $k$ objects from $n$ distinct objects is built in $k$ stages. The first position has $n$ choices, the second $n-1$, and the last $n-k+1$, so the multiplication principle gives

$$P(n,k) = n(n-1)\cdots(n-k+1) = \frac{n!}{(n-k)!}.$$

When $k = n$ this is $n!$, the number of orderings of all $n$ objects.

If repetition is allowed, each of the $k$ positions has all $n$ choices independently, so there are $n^k$ strings. If some objects are indistinguishable, dividing by the factorials of the repeat counts removes the overcount: arrangements of a multiset with $n_1$ copies of one symbol, $n_2$ of another and so on number

$$\frac{n!}{n_1!\,n_2!\cdots}.$$

For arrangements around a circle, fixing one object removes the rotational overcount, leaving $(n-1)!$ orders. These are all the same multiplication principle with the overcount divided out, which is the same move that turns permutations into combinations.
