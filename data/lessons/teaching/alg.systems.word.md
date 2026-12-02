> Content sourced from [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Modeling with Equations and Inequalities

One reason why math is important is that it allows you to model real-life situations and then use that model to ask and answer questions about the real world. In this section, we practice setting up an equation (or inequality) from a contextualized scenario, and this is a form of modeling.

## Translating Phrases into Algebraic Expressions and Equations/Inequalities

There are certain short phrases and expressions in English that have mathematical meaning,  and might show up in a modeling scenario. The following table translates some of these phrases  into algebraic expressions.

Commas matter in English, and here is an example. An expression like "two times a number increased by three" means $2(x+3)$. The multiplication is happening between "two" and "a number increased by three". This is different from "two times a number, increased by three", which means $2x+3$. The comma indicates a pause where the multiplication can be concluded, and then the addition can happen.

Complete sentences may be communicating an equation or inequality. We suggest breaking up sentences into smaller parts. There is usually a word or phrase that corresponds to the equals sign or one of the inequality symbols. For example "is" may correspond to an equal sign. These words/phrases are emphasized in this table.

Practice with translating these English phrases and sentences into math expressions, equations, and inequalities will be helpful for word problems that do have context. In the exercises for this section, you will find such practice exercises.

## Rate Models

A *rate* is a measurement that tells us how much one quantity is changing with  respect to how some other quantity is changing. For example, the number of people on earth is growing by about 2.6 people per second. Time is passing second by second, and as that change in time happens, we have a net gain of about 2.6 people. The rate we are discussing is $2.6\,\frac{\text{people}}{\text{s}}$. Note that the unit on this rate is fractional---this is common with rates.

One common class of modeling applications involve rates like these. Let's examine a first example.

**Example**

Your savings account starts with $$\$500$$. Then each month, there is an automatic deposit of $$\$150$$. You need $$\$1700$$ to afford a deposit on a new apartment. Write an equation where the solution represents how much time this will take.

Do you have an understanding of each of the numbers in this setting, and what they truly mean in context? The 500 is a number that only matters *once* in the story of this bank account: it is how much money was there when we started making automatic deposits. The 1700 also only matters *once*: at the end, we will have that much money.

But the 150 is different. Month after month, the account balance goes up by $$\$150$$. This number is used repeatedly in the scenario. It might look like it's just a dollar amount, but it's actually a *rate*: it's $150\,\frac{\text{dollar}}{\text{month}}$.

If you have any uncertainty about understanding a rate value, it can help to make a table. We know the account balance is changing month by month, so it makes sense to track the months and the account balance.

In the first column, we go up by one month from one row to the next. In the second column, we go up by $$\$150$$ from one row to the next. If you are able to build a table like this, then you are dealing with a rate. In the second column, values increase by 150 dollars. In the first column, values increase by 1 month. The rate we are working with comes from dividing these: $\frac{150\,\text{dollars}}{1\,\text{month}}$, which is just $150\,\frac{\text{dollar}}{\text{month}}$.

Now that we've spent time making sure we understand the meaning of the numbers in this story, we can try to do what we were asked to do: write an equation where the solution represents how much time it will take to reach $$\$1700$$. It's kind of a big deal to *clearly identify what variable* we will use. Our task is to write an equation where the solution represents "how much time" and we are measuring time in months. So one perfectly fine choice we can make is to let $m$ be our variable, where $m$ stands for the number of months it will take to reach $$\$1700$$. (Another common choice would be to use $t$, since it stands for an amount of time.)

What will the equation look like? For this example, let's return to the table we made earlier. Was there a pattern connecting the left column to the right column? For example in the left column there is a row where 3 months have passed. At that time, we have $$\$950$$. How did that $$\$950$$ come about? Well, we started with $$\$500$$ and then added $$\$150$$ not once, not twice, but three times. As an equation:

$$
 500+150(3)=950 
$$

Thinking in this manner, we can grow the table to show this pattern and extend it to when $m$ months have passed, even without a value in mind for $m$.

![A line starting at 500 dollars and rising 150 dollars a month, passing (3, 950) and reaching the 1700 dollar target after eight months.](/diagrams/algebra/savings-growth.svg)

We want there to be $$\$1700$$ at the end, so apparently we want:

$$
 500 + 150m = 1700 
$$

And that was our objective: to write down that equation. Right now we are not interested in actually solving this equation. The skill of *setting up* that equation is challenging enough, and this section only focuses on that setup.

There are some things worth noticing in this last example. There was a *starting value* for the account balance ($$\$500$$), a *rate* at which the account balance was changing ($150\,\frac{\text{dollars}}{\text{month}}$), and a *final value* (*\$1700*). In the end, we had the equation

$$
 (\text{initial value}) \pm (\text{rate})\cdot\text{variable} = (\text{final value}) 
$$

and the variable represented how much the other quantity (time in this case, not the account balance) has changed. The $\pm$ is a $+$ if the quantity is growing, and is a $-$ if the quantity is reducing. This is a common setup for modeling with rates.

**Example**

A bathtub contains $2.5\,\text{ft}^{3}$ of water. More water is being poured in at a rate of $1.75\,\text{ft}^{3}$ per minute. Write an equation where the solution represents when the amount of water in the bathtub will reach $6.25\,\text{ft}^{3}$.

In this example, we have an initial amount of water ($2.5\,\text{ft}^{3}$), a rate at which the amount of water is changing ($1.75\,\text{ft}^{3}$), and a final amount of water we are going to reach ($6.25\,\text{ft}^{3}$). So we can use the pattern for rate modeling from   .

We should clearly identify the variable first though. The solution is supposed to represent an amount of time. So a reasonable variable to use is $t$. Let $t$ be the amount of time, in minutes, that it takes for the tub to reach $6.25\,\text{ft}^{3}$. And we have the equation:

$$
 2.5 + 1.75t = 6.25 
$$

(We are not concerned with solving this equation at this time.)

**Exercise**

**Exercise**

## Percent Applications

the section  reviews the fundamentals of working with percentages. Here we look at some scenarios where there is an equation to set up based on percentages. One important consideration is that when doing math with percentages, it's almost always best to rewrite each percentage as a decimal. For example, $18\%$ should be written as 0.18 if you are going to use it to do algebra or arithmetic.

**Example**

Jakobi's annual salary as a nurse this year is $$\$73{,}290$$. That's following a $4\%$ raise over last year's salary. Write a linear equation modeling this scenario, where the solution represents Jakobi's salary from the previous year.

As soon as you understand that the solution will be Jakobi's salary from last year, that is when you should clearly define a variable. Since it will represent a salary, we choose to use $S$ as the variable. Let $S$ represent Jakobi's salary from last year.

To set up the equation, we need to think about how he arrived at this year's salary. His employer took last year's salary and added $4\%$ to that. In a diagram, we have:

$$
 (\text{last year's salary})+(4\%\text{ of last year's salary}) = (\text{this year's salary}) 
$$

We represent "$4\%$ of last year's salary" with $0.04S$ since 0.04 is the decimal equivalent to $4\%$. So out equation is:

$$
 S + 0.04S = 73290 
$$

For now we are not trying to solve this equation, just practice setting it up.

We can see a pattern here that may help with future percent applications.

$$
 (\text{initial value}) \pm (\text{percent as decimal})\cdot(\text{initial value}) = (\text{final value}) 
$$

In Jakobi's situation, his salary rose, so the $\pm$ symbols would be a $+$. We can imagine other applications (like a discount at a clothing store) where the initial value is reduced, and then the $\pm$ symbol would be a $-$.

Note the variable in Jakobi's situation is an initial value and it appears twice in the equation. This is common with percent application modeling.

**Exercise**

**Example**

The cost of a refrigerator after a $15\%$ discount is $$\$612$$. Write a linear equation modeling this scenario where the original price of the refrigerator (before the discount was applied) is the solution.

We'll let $p$ be the original price of the refrigerator. To obtain the discounted price, we would have to take the original price and *subtract*$15\%$ of that amount. In a diagram, we have:

$$
 (\text{original price})-(15\%\text{ of the original price}) = (\text{discounted price}) 
$$

So given the details of this refrigerator sale and our choice to use $p$ to represent the original price, we have:

$$
 p - 0.15p = 612 
$$

We are happy to write this equation down and do not need to solve it for now.

**Exercise**

## Inequalities in Modeling

Occasionally an equation is not the most appropriate tool for a model, and an inequality is better. To identify when an inequality is more appropriate, look for words/phrases like "at least", "at most", "minimum", "maximum", "no more than", "no less than", and more.

**Example**

The car share company Zipcar has a one-time registration fee of $$\$35$$ and charges $$\$9.50$$ per hour for use of their vehicles. Hana wants to use Zipcar this semester and has a maximum budget of $$\$300$$. Write a linear inequality representing this scenario, where the solution set represents how many hours total this semester that she could use a Zipcar vehicle.

The solution will represent a number of hours which is an amount of time. So we choose to use $t$ as the variable. Let $t$ be the number of hours that Hana drives a Zipcar this semester.

This exercise is much like the rate exercises from  the subsection . We have an initial expense: the $$\$35$$ one-time registration fee. We have a rate: $9.50\,\frac{\text{dollar}}{\text{hour}}$. And we have a final cost to work with: $$\$300$$. However we are not exactly trying to make Hana blow through her entire budget, so it's not appropriate to write the equation $35 + 9.50t = 300$. The $$\$300$$ is her *maximum*. It's totally fine (and encouraged!) for her to spend less than that. So we need to set this up using an inequality symbol. We need

$$
\begin{aligned}(\text{registration fee}) + (\text{cost of hours driven}) &\leq (\text{budget maximum}) \\ 35 + 9.50t &\leq 300\end{aligned}
$$

For now it is enough to write down this inequality, and we will solve it later.

**Exercise**

##

**Exercise**

In a word problem where there is some kind of rate, it can help you to understand the pattern if you make a .

**Exercise**

It is common to come across a word problem where some percent is either added or subtracted from an unknown original value. With the approach described in this section for setting up an equation, how many times will you use the variable in such an equation?

**Exercise**

Is there any difference between these three phrases, or do they all mean the same thing?

-
-
-

##

## Theorem (modelling with a linear system)

A word problem with two unknown quantities becomes a system when one equation encodes a total and another encodes a relationship; solving the system gives the quantities, which must then be checked against the units and the context.

## Proof

Naming the unknowns $x$ and $y$, each stated fact translates into one linear equation because totals and proportional relationships are linear in the unknowns. The solution of the system satisfies every stated fact by construction, and any additional constraints such as nonnegativity are checked afterwards.

## Worked example

Tickets cost $\$5$ for children and $\$9$ for adults. 200 tickets sold for $\$1400$. How many of each?

**Step 1.** Let $c$ and $a$ be the counts: $c+a=200$.

**Step 2.** Revenue: $5c+9a=1400$.

**Step 3.** Substitute $c=200-a$: $1000-5a+9a=1400$, so $4a=400$ and $a=100$, $c=100$.

**Answer.** 100 children and 100 adults.

**Check.** $100+100=200$ tickets and $500+900=1400$ dollars.

### Common mistake

Mixing the units, such as adding a count to a dollar amount, which produces an equation with no meaning.
