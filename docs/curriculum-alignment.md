# Curriculum alignment: 5th grade, Portugal

**Checked:** 2026-12-13, against the official documents from the Direção-Geral da Educação (DGE). Every curriculum quote and topic below was read in the official PDF itself. The status facts (despachos, consultation dates, pilot, entry into force) come from the DGE news page and the press articles in [Sources](#sources).

The AE are the national **minimum**: a school may teach more, or teach it earlier. "6th-grade content" below means "beyond the 5th-grade minimum", not "she cannot have seen it".

TPC+ must practise what she is learning at school. This page records which official documents apply in the 2026/27 school year, what they say about the topics the app covers, and where the app goes beyond them.

## Which documents apply in 2026/27

| Subject | Document in force | Status |
|---|---|---|
| Maths | *Aprendizagens Essenciais* (AE), Matemática 5.º ano, revised 29/12/2021 | Approved by Despacho n.º 8209/2021. In force for the 5th grade since 2022/23 |
| HGP | *Aprendizagens Essenciais*, História e Geografia de Portugal 5.º ano, July 2018 | In force under Despacho n.º 6944-A/2018 |

The DGE also publishes 5th-grade AE dated **March 2026**. These are the **revised AE**:
- they were in public consultation from 27 March to 28 April 2026;
- they were tried in about 13 school groups in 2025/26;
- they are planned to take effect in **2027/28**.

For the topics TPC+ covers, the March 2026 versions have the same content:
- in maths, the fraction objectives are word for word the same;
- in HGP, the themes are the same.

The revision mainly adds performance descriptors. The app is therefore aligned with both versions.

## Maths: what the app practises

| App skill and level | 5th-grade AE (2021) | Verdict |
|---|---|---|
| `mat.fracoes_equivalentes` L1, complete 2/3 = ?/12 | "Reconhecer e determinar frações equivalentes através de uma relação multiplicativa" | ✅ In the 5th grade |
| `mat.fracoes_equivalentes` L2, simplify to the irreducible fraction | Finding an equivalent fraction is in the 5th grade. **"Frações irredutíveis"** is a named topic of the **6th-grade** AE ("Determinar a fração irredutível equivalente a uma fração dada") | ⚠️ Borderline. Dividing both terms is in the 5th grade; the word *irredutível* belongs to the 6th. Reworded in version 2 |
| `mat.fracoes_equivalentes` L3, choose the equivalent fraction | Same objective as L1 | ✅ In the 5th grade |
| `mat.fracoes_somar_subtrair` L1, same denominator | The simplest case of the 5th-grade objective | ✅ In the 5th grade |
| `mat.fracoes_somar_subtrair` L2, one denominator is a multiple of the other | "Adicionar e subtrair frações, **em casos em que um denominador é múltiplo do outro**" | ✅ Exactly the 5th-grade objective |
| `mat.fracoes_somar_subtrair` L3 (version 1), unrelated denominators, irreducible answer | The 6th-grade AE: "Adicionar e subtrair frações, **reduzindo ao mesmo denominador**", plus irreducible fractions | ❌ **6th-grade content**. Replaced in version 2, see [Fix](#fix-done-2026-12-13) |
| `mat.fracao_de_quantidade` L1–L3, fraction of a quantity, word problems | "Multiplicar uma fração por um número natural, dando significado à fração como **operador**" (example in the AE: 3/4 × 12 via 1/4 × 12) | ✅ In the 5th grade. The worked steps use the same method as the AE example |

Guided levels ([ADR-025](adr/025-guided-level-progression.md)) mean she reaches L3 only after passing L2. Even so, a level beyond the 5th-grade minimum is the wrong reward for passing. A fix is proposed below.

The test review session (ADR-024) did not serve this level. For a maths test without topics, it plans equivalent fractions L1, add/subtract L2, fraction of a quantity L3, then equivalent fractions L1 and add/subtract L2 again.

### 5th-grade maths the app does not cover yet

These are the topics and subtopics in the 5th-grade table of the 2021 AE, by theme:

- **Numbers:**
  - multiples and divisors;
  - prime numbers below 100;
  - powers;
  - percentages as fractions with denominator 100;
  - ordering fractions and decimals on the number line (comparing two fractions is covered since v0.15.0);
  - multiplying and dividing with decimals;
  - mental calculation with fractions and decimals.
- **Algebra:**
  - growth sequences and their rules;
  - algebraic expressions with letters, and equivalent expressions.
- **Data:**
  - statistical questions, collecting data and frequency tables;
  - pie charts, bar charts and side-by-side bar charts, and reading charts critically;
  - the mean;
  - relative frequency as an estimate of probability.
- **Geometry and measurement:**
  - lines, rays and segments, and their relative position;
  - measuring, drawing and classifying angles;
  - classifying and constructing triangles, and triangle congruence criteria;
  - plane figures of equal area, and the area of the parallelogram and the triangle;
  - properties of polyhedra and their nets.

Fractions are still the right first topic:
- [M0](m0-discovery.md) chose them as the classic 5th-grade hurdle and the best fit for exact arithmetic;
- multiples and divisors come next naturally, since the AE link them to operations with fractions.

The national curriculum says *what* the 5th grade covers. It does not give the *order*: each school decides that in its yearly plan (*planificação*).

Her textbook is written for the 2021 AE (its cover carries the AE seal) and comes in two parts: part 1 for the first semester, part 2 for the second. Its index was checked on 2026-12-13 from a photo, which stays private. Part 1 follows the 5th-grade AE in the same order:

| Part 1 chapter | Sections | In the app |
|---|---|---|
| 1. Natural numbers | Multiples and divisors · Prime numbers · Powers | ❌ Not yet |
| 2. Fractions, decimals and percentages | 1. Fraction as part of a whole and as a quotient | ❌ Not yet |
| | 2. Equivalent fractions; comparing and ordering | ✅ Equivalent fractions, comparing two fractions (ordering not yet) |
| | 3. Adding and subtracting fractions | ✅ L1–L3 (since version 2) |
| | 4. Multiplying a natural number by a fraction | ✅ Fraction of a quantity |
| | 5. Multiplying with decimals · 6. Dividing with decimals · 7. Percentages | ❌ Not yet |
| 3. Angles and triangles | Lines · Angles · Triangles · Triangle inequality, congruence, construction | ❌ Not yet (geometry needs drawing, not only typed answers) |

So the app covers sections 2–4 of chapter 2. Chapter 1 (multiples, divisors, primes, powers) comes before it in the book, and it fits the exact engine as well as fractions do: every answer is a whole number or a list of them. It is the next maths skill to add. Which section her class is on now is confirmed from her teachers' test topics.

## HGP: what the 5th grade covers

The app has no HGP exercises yet (planned for [M5](milestones.md)). The 5th-grade AE have three themes:

1. **The Iberian Peninsula: location and natural setting.** Maps (compass rose, legend, scale), the geometric elements of the globe (equator, tropics, hemispheres), locating Portugal, relief, climate, rivers, vegetation, and how people change the landscape.
2. **The Iberian Peninsula: from the first peoples to the founding of Portugal.**
   - The first peoples: hunter-gatherers versus farming communities, and the *castros*.
   - The Romans: resistance to them, their legacy, and dating with BC and AD.
   - The Muslims: their occupation, their legacy, and the Reconquista.
   - The founding of the kingdom: the County of Portugal, D. Afonso Henriques, the Treaty of Zamora, and papal recognition.
3. **Portugal from the 13th to the 17th century.**
   - 13th-century society: clergy, nobility and people; the Jewish and Muslim communities; fairs; the Treaty of Alcanizes in 1297.
   - The 1383–85 crisis: the Master of Avis, Nuno Álvares Pereira, the Cortes of Coimbra and Aljubarrota.
   - The 15th and 16th centuries: the African coast, ships and instruments, Prince Henry and D. João II, the great voyages, the empire, the slave trade, and the Manueline style.
   - The Iberian Union and the Restoration of 1640.

M5 starts from this list. The topics catalogue ([ADR-004](adr/004-fixed-catalogue-of-topics.md)) takes its HGP IDs from these themes.

## Fix (done 2026-12-13)

1. **`mat.fracoes_somar_subtrair` level 3** is now a 5th-grade level, in generator **version 2**. It has three terms whose denominators form a chain (each divides the next), as in "1 + 1/5 + 1/10", an example from the AE itself.
   - A whole number may come first.
   - Every partial result stays positive.
   - Results above 1 are fine.
   - An unsimplified answer is accepted, because simplifying is not asked at this level.
2. **`mat.fracoes_equivalentes` level 2**, in **version 2**, still asks for the simplest form, but in 5th-grade words:
   - the prompt is "Simplifica 18/24 o mais que conseguires";
   - the almost-right feedback is "Quase! Está certo, mas ainda dá para simplificar mais. Fica 3/4.";
   - "irredutível" no longer appears in what she reads.
3. **Retired references.** Version 1 references of both skills are retired (ADR-022): a session that was open during the deploy gets "this exercise changed" and starts again. The attempt log and the unlocked levels are not affected.

Still open: a short note per skill in the catalogue naming the AE objective it practises, so this check is repeatable.

## Sources

- DGE, *Aprendizagens Essenciais*, Matemática 5.º ano (revised 29/12/2021): https://www.dge.mec.pt/sites/default/files/Curriculo/Aprendizagens_Essenciais/2_ciclo/ae_mat_5.o_ano.pdf
- DGE, *Aprendizagens Essenciais*, Matemática 6.º ano: https://www.dge.mec.pt/sites/default/files/Curriculo/Aprendizagens_Essenciais/2_ciclo/ae_mat_6.o_ano.pdf
- DGE, revised AE, Matemática 5.º ano (March 2026): https://www.dge.mec.pt/sites/default/files/5_matematica.pdf
- DGE, *Aprendizagens Essenciais*, HGP 5.º ano (July 2018): https://dge.mec.pt/sites/default/files/Curriculo/Aprendizagens_Essenciais/2_ciclo/5_historia_e_geografia_de_portugal.pdf
- DGE, revised AE, HGP 5.º ano (March 2026): https://www.dge.mec.pt/sites/default/files/5_hgp.pdf
- DGE, news on the 2021 maths AE and when they take effect: https://www.dge.mec.pt/noticias/aprendizagens-essenciais-de-matematica
- Public consultation on the revised AE (until 28 April 2026): https://docentes.pt/revisao-das-aprendizagens-essenciais-consulta-publica-ate-28-de-abril/
- Revised AE expected in 2027/28: https://hrportugal.sapo.pt/curriculos-dos-1-o-e-2o-ciclos-vao-ser-revistos-garante-ministro-da-educacao-veja-o-que-muda-ja-em-2027/ and https://ordembiologos.pt/blog/noticias-da-ordem-1/aprendizagens-essenciais-a-revisao-a-espera-de-revisao-107
- Teachers in the 2025/26 pilot: https://www.publico.pt/2026/05/16/sociedade/noticia/professores-testaram-novas-aprendizagens-essenciais-muda-diaadia-2174944
