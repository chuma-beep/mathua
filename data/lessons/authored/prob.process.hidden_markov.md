# Hidden Markov models

Hidden Markov models belongs to probability_theory.processes. This lesson separates the idea into three question families: transition and emission, forward probability and Viterbi path. Each section names the object, shows the computation and states how to check the result.

## Transition and emission

The first family asks for transition and emission. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Forward probability

The second family asks for forward probability. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Viterbi path

The third family asks for Viterbi path. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood hidden markov models, not just memorised a formula.

## Theorem (the forward recursion)

Let \(X_t\) be a Markov chain with initial distribution \(\pi\) and transition matrix \(A=(a_{ij})\), and let observations satisfy \(P(Y_t=y\mid X_t=j)=b_j(y)\). Define
\[
\alpha_t(j)=P(Y_1=y_1,\dots,Y_t=y_t,\;X_t=j).
\]
Then
\[
\alpha_1(j)=\pi_jb_j(y_1),\qquad
\alpha_t(j)=b_j(y_t)\sum_{i}\alpha_{t-1}(i)a_{ij},
\]
and the likelihood of the observation string is \(P(Y_1=y_1,\dots,Y_T=y_T)=\sum_j\alpha_T(j)\). The recursion costs \(O(TK^{2})\) for \(K\) states.

## Proof

For \(t=1\), the event is \(\{X_1=j\}\cap\{Y_1=y_1\}\), and the chain and emission factors multiply:
\[
\alpha_1(j)=P(X_1=j)P(Y_1=y_1\mid X_1=j)=\pi_jb_j(y_1).
\]
For \(t\ge2\), condition on the previous state:
\[
\alpha_t(j)=P(Y_1,\dots,Y_t,X_t=j)
=P(Y_t=y_t\mid X_t=j)\sum_iP(Y_1,\dots,Y_{t-1},X_{t-1}=i,X_t=j).
\]
The Markov property makes the last probability \(P(Y_1,\dots,Y_{t-1},X_{t-1}=i)a_{ij}=\alpha_{t-1}(i)a_{ij}\), and the emission probability is \(b_j(y_t)\). Summing over the \(K\) values of \(j\) at the final step marginalizes the hidden state and gives the likelihood. Each of the \(T\) steps touches \(K^{2}\) transition entries.

## Worked example

A two-state chain has
\[
\pi=(0.5,0.5),\qquad
A=\begin{pmatrix}0.9&0.1\\0.2&0.8\end{pmatrix},
\]
and emissions \(b_1(1)=0.8\), \(b_2(1)=0.3\). Compute the likelihood of the observation string \((1,1)\).

First step:
\[
\alpha_1=(0.5\cdot0.8,\;0.5\cdot0.3)=(0.4,\;0.15).
\]
Second step, state 1:
\[
\alpha_2(1)=0.8\,(0.4\cdot0.9+0.15\cdot0.2)=0.8(0.36+0.03)=0.312.
\]
Second step, state 2:
\[
\alpha_2(2)=0.3\,(0.4\cdot0.1+0.15\cdot0.8)=0.3(0.04+0.12)=0.048.
\]
The likelihood is the sum, \(0.312+0.048=0.36\).

**Answer.** \(P(Y_1=1,Y_2=1)=0.36\). The posterior over the hidden state at time 2 is \((0.312,0.048)/0.36\approx(0.867,0.133)\).

**Check.** Enumerate the two paths directly: starting in state 1 gives \(0.5\cdot0.8\cdot(0.9\cdot0.8+0.1\cdot0.3)=0.5\cdot0.8\cdot0.75=0.30\); starting in state 2 gives \(0.5\cdot0.3\cdot(0.2\cdot0.8+0.8\cdot0.3)=0.5\cdot0.3\cdot0.40=0.06\). The total \(0.36\) matches the recursion.

### Common mistake

The forward variable \(\alpha_t(j)\) is a joint probability, not the posterior \(P(X_t=j\mid Y_1,\dots,Y_t)\). To obtain the posterior, divide by the likelihood \(\sum_j\alpha_t(j)\). Reporting \(\alpha\) as a probability of the state is only correct after that normalisation.
