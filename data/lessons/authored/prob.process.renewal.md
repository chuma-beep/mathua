# Renewal theory

Renewal theory belongs to probability_theory.processes. This lesson separates the idea into three question families: renewal function, interarrival mean and asymptotic rate. Each section names the object, shows the computation and states how to check the result.

## Renewal function

The first family asks for renewal function. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Interarrival mean

The second family asks for interarrival mean. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Asymptotic rate

The third family asks for asymptotic rate. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood renewal theory, not just memorised a formula.

## Theorem (the elementary renewal theorem)

Let \(X_1,X_2,\dots\) be independent positive interarrival times with mean \(\mu<\infty\), let \(S_n=X_1+\dots+X_n\), and let \(N(t)=\max\{n:S_n\le t\}\). Then
\[
\frac{N(t)}{t}\to\frac{1}{\mu}\quad\text{almost surely,}
\qquad
\frac{E[N(t)]}{t}\to\frac{1}{\mu}.
\]
The second statement is the elementary renewal theorem.

## Proof

By definition \(S_{N(t)}\le t<S_{N(t)+1}\). Divide by \(N(t)>0\):
\[
\frac{S_{N(t)}}{N(t)}\le\frac{t}{N(t)}<\frac{S_{N(t)+1}}{N(t)}.
\]
As \(t\to\infty\), \(N(t)\to\infty\) almost surely because the interarrival times are positive. The strong law of large numbers gives \(S_n/n\to\mu\), so both ends of the inequality tend to \(\mu\), and the squeeze gives \(t/N(t)\to\mu\). Inverting yields \(N(t)/t\to1/\mu\).

For the expectation, the same inequality is taken in expectation. Passing the limit requires the overshoot \(S_{N(t)+1}-t\) to be uniformly integrable; under the finite-mean assumption this holds, and the result is \(E[N(t)]/t\to1/\mu\).

## Worked example

Interarrival times are uniform on \(\{1,2,3\}\), so \(\mu=2\). Let \(u_n=P(\text{a renewal occurs at step }n)\). Compute the renewal function \(m(4)=E[N(4)]\).

The renewal probabilities satisfy \(u_0=1\) and, by conditioning on the first interarrival time,
\[
u_n=\tfrac13\left(u_{n-1}+u_{n-2}+u_{n-3}\right),
\]
with \(u_n=0\) for \(n<0\). Hence
\[
u_1=\tfrac13,\quad
u_2=\tfrac13\left(\tfrac13+1\right)=\tfrac49,\quad
u_3=\tfrac13\left(\tfrac49+\tfrac13+1\right)=\tfrac{16}{27},
\]
\[
u_4=\tfrac13\left(\tfrac{16}{27}+\tfrac49+\tfrac13\right)
=\tfrac13\cdot\tfrac{37}{27}=\tfrac{37}{81}.
\]
Therefore
\[
m(4)=u_1+u_2+u_3+u_4
=\tfrac{27+36+48+37}{81}=\tfrac{148}{81}\approx1.827.
\]

**Answer.** \(m(4)=148/81\approx1.827\), below the asymptotic value \(t/\mu=2\).

**Check.** Each \(u_n\) is a probability, and \(m(4)\) is a sum of four probabilities, so it cannot exceed \(4\); it also cannot exceed \(2\) by the asymptotic rate at this horizon. The recursion uses \(u_0=1\) because a renewal occurs at time zero by convention. Recomputing \(u_3\) with the same three terms gives \(16/27\), so the later values are consistent.

### Common mistake

The renewal count is not exactly \(t/\mu\) at a finite time. Here the asymptotic rate predicts \(2\) renewals by time \(4\), while the exact mean is \(1.827\). The limit describes a long horizon, and the gap is the lattice effect of integer interarrival times.
