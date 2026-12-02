# Newton's Law of Cooling

**Newton's law of cooling:** The rate at which an object cools is proportional to the difference between its temperature and the ambient temperature: $T' = -k(T - T_{env})$ with $k > 0$. The solution is $T(t) = T_{env} + (T_0 - T_{env})e^{-kt}$.

## The rate follows the temperature gap

When the object is far from room temperature it cools quickly; as the gap shrinks, cooling slows. The model therefore predicts an exponential approach rather than a linear one, and the constant $k$ depends on the object and its surroundings.

## Worked: a cooling body

1. A body at 90 C is placed in a 20 C room, and the model is $T(t) = 20 + 70e^{-0.1t}$.
2. The temperature excess is $70e^{-0.1t}$.
3. After 10 minutes the excess is $70e^{-1} \approx 25.75$, so the body is about 45.75 C.

## The ambient limit

As $t \to \infty$ the exponential term vanishes and $T \to T_{env}$: the object approaches room temperature but never crosses it in the model. The ambient temperature is the constant term, and the initial temperature is $T_{env}$ plus the coefficient of the exponential. A negative $k$ would model heating away from the ambient value, which is unphysical for passive cooling.

## Theorem (Newton's law of cooling)

If an object at temperature $T$ sits in surroundings at $T_s$, then
$$ T(t)=T_s+(T_0-T_s)e^{-kt} $$
with $k>0$ determined by one measurement; the difference $T-T_s$ decays exponentially.

## Proof

The law states $\dfrac{dT}{dt}=-k(T-T_s)$. Let $u=T-T_s$; then $u'=-ku$, whose solutions are $u=u_0e^{-kt}$ by separation. Adding $T_s$ gives the formula. Since $k>0$, $u\to0$ and $T\to T_s$.

## Worked example

A drink cools from $90^\circ$C to $60^\circ$C in 20 minutes in a $20^\circ$C room. Find $k$ and the time to reach $45^\circ$C.

**Step 1.** $T_0-T_s=70$, so $60=20+70e^{-20k}$.

**Step 2.** $40=70e^{-20k}$ gives $e^{-20k}=\dfrac47$.

**Step 3.** $k=\dfrac{\ln(7/4)}{20}=\dfrac{0.559616}{20}=0.0279808$ per minute.

**Step 4.** For $45^\circ$C: $25=70e^{-kt}$, so $e^{-kt}=\dfrac{25}{70}=\dfrac{5}{14}$ and $t=\dfrac{\ln(14/5)}{k}=\dfrac{1.029619}{0.0279808}\approx36.80$ minutes.

**Answer.** $k\approx0.02798$ per minute and about $36.8$ minutes to reach $45^\circ$C.

**Check.** At $t=20$ the formula returns $20+70\cdot\frac47=60$; at $t=36.80$ it returns $20+70\cdot\frac5{14}=45$.

### Common mistake

Fitting $T$ itself as an exponential, $T=Ae^{-kt}$, instead of the difference $T-T_s$. That forces $T\to0$ rather than $T\to T_s$, contradicting the room temperature.
