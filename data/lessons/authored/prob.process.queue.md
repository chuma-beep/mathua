# Queueing processes

Queueing processes belongs to probability_theory.processes. This lesson separates the idea into three question families: traffic intensity, stationary distribution and expected queue length. Each section names the object, shows the computation and states how to check the result.

## Traffic intensity

The first family asks for traffic intensity. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Stationary distribution

The second family asks for stationary distribution. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Expected queue length

The third family asks for expected queue length. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood queueing processes, not just memorised a formula.

## Theorem (the M/M/1 stationary law)

For an M/M/1 queue with arrival rate \(\lambda\), service rate \(\mu\) and traffic intensity \(\rho=\lambda/\mu<1\), the stationary number in the system is
\[
\pi_n=(1-\rho)\rho^{n},\qquad n=0,1,2,\dots
\]
The stationary mean is \(L=\rho/(1-\rho)\), and Little's law gives the mean sojourn time \(W=L/\lambda=1/(\mu-\lambda)\).

## Proof

The birth-death balance equations equate the flow up from state \(n\) with the flow down from state \(n+1\):
\[
\pi_n\lambda=\pi_{n+1}\mu.
\]
Thus \(\pi_{n+1}=\rho\pi_n\), and induction gives \(\pi_n=\pi_0\rho^{n}\). Normalising,
\[
1=\sum_{n\ge0}\pi_0\rho^{n}=\frac{\pi_0}{1-\rho},
\]
so \(\pi_0=1-\rho\). The mean is
\[
L=\sum_{n\ge0}n(1-\rho)\rho^{n}
=(1-\rho)\frac{\rho}{(1-\rho)^{2}}
=\frac{\rho}{1-\rho}.
\]
Little's law \(L=\lambda W\) then gives \(W=\rho/(\lambda(1-\rho))=1/(\mu-\lambda)\).

## Worked example

An M/M/1 queue has arrivals at \(\lambda=2\) per minute and service at \(\mu=3\) per minute. Find the stationary distribution, the mean number in the system, the mean sojourn time and the probability that at least three customers are present.

The traffic intensity is \(\rho=2/3\), so
\[
\pi_n=\tfrac13\left(\tfrac23\right)^{n}.
\]
The mean number is
\[
L=\frac{2/3}{1/3}=2,
\]
and the mean sojourn time is
\[
W=\frac{1}{3-2}=1\ \text{minute}.
\]
Finally,
\[
P(N\ge3)=\rho^{3}=\frac{8}{27}\approx0.2963.
\]

**Answer.** \(\pi_n=(1/3)(2/3)^{n}\), \(L=2\), \(W=1\) minute, \(P(N\ge3)=8/27\approx0.2963\).

**Check.** Little's law checks the pair: \(L=\lambda W=2\cdot1=2\). The distribution sums to one because \(\sum(1/3)(2/3)^{n}=1\). The tail formula \(P(N\ge n)=\rho^{n}\) applies to the geometric stationary law.

### Common mistake

Traffic intensity below one makes the queue stable, but it does not by itself give a finite mean waiting time for every service-time distribution. Stability of the number in the system and finiteness of the mean sojourn time are separate facts, and heavy-tailed service times can leave the mean waiting time infinite even when \(\rho<1\).
