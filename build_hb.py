from docx import Document
from docx.oxml import OxmlElement
from docx.oxml.ns import qn
from docx.opc.constants import RELATIONSHIP_TYPE as RT
from docx.shared import Inches
urls=['https://genshin-impact.fandom.com/wiki/Elemental_Reaction#cite_note-3','https://library.keqingmains.com/combat-mechanics/elemental-effects/transformative-reactions','https://keqingmains.com/q/lisa-quickguide/']
for lang,body in [('ES','''Hyperbloom en Genshin Impact | Prueba de reducción de DEF
¿Puede una reducción del 15 % de DEF aumentar en un punto el daño visible de Hyperbloom? La [nota 3 de la wiki] incluye un factor de DEF que puede cambiar el redondeo cuando el daño está justo por debajo de medio punto.
Predicción para la grabación
Usa a Lisa de nivel 90 con su cuarta pasiva de ascensión desbloqueada y un enemigo de nivel 90 con 950 de DEF y 10 % de resistencia Dendro. Mantén constantes la Maestría Elemental (ME) y la resistencia. Evita bonos de reacción, críticos y otras reducciones de DEF.
Con x de ME y d de DEF, la [fórmula de Hyperbloom] con el factor de la wiki es
D(x,d) = 3 × 1446,853458 × (1 + 16x / (2000 + x)) × 0,9 × 99999999 / (99999999 + d)
Con 1018 de ME exactos, al pasar de 950 a 807,5 de DEF el daño pasa de 24989,48186 a 24989,51747. Si se redondea al entero más cercano, debería verse 24989 y luego 24990.
Otras opciones de ME exacta y daño previsto antes y durante la reducción
658 ME → 19379 y 19380     692 ME → 19973 y 19974     810 ME → 21923 y 21924
Procedimiento en una toma continua
1. Muestra la versión, el equipo, el arma, los artefactos y la ME de Lisa. Enseña en la hoja cómo suman los valores internos sin redondear. Identifica al enemigo y muestra su nivel.
2. A. Crea un solo núcleo con Hydro y Dendro. Actívalo con un ataque cargado de Lisa. Registra el número verde del proyectil de Hyperbloom. Repite tres veces en total.
3. B. Sin núcleos en el suelo, lanza la definitiva de Lisa. Su [pasiva de ascensión] reduce la DEF un 15 % durante 10 s tras cada impacto. Graba el último impacto en el enemigo. Cuando desaparezca el campo, repite la prueba antes de que pasen 10 s desde ese impacto. Renueva la definitiva para cada intento hasta tener tres lecturas válidas.
4. A de nuevo. Espera más de 10 s desde el último impacto de la definitiva y repite el paso 2. Mantén al mismo enemigo en la misma fase. Si se superponen números, repite la toma.
Resultados y evidencia en video
Versión ____   Enemigo ____   ME exacta ____   Enlace a la hoja ____
A (min:s) ____   Daños ____ / ____ / ____      B (min:s) ____   Daños ____ / ____ / ____
A final (min:s) ____   Daños ____ / ____ / ____      Diferencia observada ____
El patrón esperado es N, N + 1 y N. Si no se reproduce, conserva las lecturas y explica cualquier cambio en las condiciones. Un salto de un punto respalda la predicción sin determinar por sí solo el coeficiente exacto.
Conclusión ____      Enlace al video completo ____'''),('EN','''Hyperbloom in Genshin Impact | DEF reduction test
Can a 15% DEF reduction raise displayed Hyperbloom damage by one point? [Wiki note 3] includes a DEF multiplier that can change the displayed integer when damage falls just below a half-point threshold.
Prediction for the recording
Use level 90 Lisa with her fourth ascension passive unlocked and a level 90 enemy with 950 DEF and 10% Dendro RES. Keep Elemental Mastery (EM) and resistance constant. Exclude reaction bonuses, critical hits and other DEF reductions.
For x EM and d DEF, the [Hyperbloom formula] with the wiki multiplier is
D(x,d) = 3 × 1446.853458 × (1 + 16x / (2000 + x)) × 0.9 × 99999999 / (99999999 + d)
At exactly 1018 EM, reducing DEF from 950 to 807.5 changes damage from 24989.48186 to 24989.51747. Rounding to the nearest integer should give 24989 and then 24990.
Alternative exact EM values and predicted damage before and during DEF reduction
658 EM → 19379 and 19380     692 EM → 19973 and 19974     810 EM → 21923 and 21924
Procedure for one continuous recording
1. Show the game version, party, Lisa’s weapon, artifacts and EM. Show how the unrounded stat values add up in the spreadsheet. Identify the enemy and show its level.
2. A. Create one Dendro Core with Hydro and Dendro. Trigger it with Lisa’s Charged Attack. Record the green damage number from the Hyperbloom projectile. Collect three readings.
3. B. With no cores on the ground, cast Lisa’s Burst. Her [ascension passive] reduces DEF by 15% for 10 seconds after each hit. Capture the last hit on the enemy. Once the field disappears, repeat the test within 10 seconds of that hit. Cast the Burst again for each trial until you have three valid readings.
4. Return to A. Wait more than 10 seconds after the last Burst hit and repeat step 2. Keep the same enemy in the same phase. Repeat the take if damage numbers overlap.
Results and video evidence
Version ____   Enemy ____   Exact EM ____   Spreadsheet link ____
A (min:s) ____   Hits ____ / ____ / ____      B (min:s) ____   Hits ____ / ____ / ____
Final A (min:s) ____   Hits ____ / ____ / ____      Observed difference ____
The expected sequence is N, N + 1, N. If it does not repeat, keep the readings and describe any changes in conditions. A one-point increase supports the prediction but cannot establish the exact coefficient on its own.
Conclusion ____      Full video link ____''')]:
 doc=Document()
 sec=doc.sections[0]
 sec.left_margin=sec.right_margin=Inches(.8)
 sec.top_margin=sec.bottom_margin=Inches(.65)
 links=iter(urls)
 for line in body.replace('cuarta pasiva de ascensión','pasiva de cuarta ascensión').splitlines():
  p=doc.add_paragraph()
  if '[' in line:
   a,t=line.split('[');t,b=t.split(']')
   p.add_run(a)
   h=OxmlElement('w:hyperlink'); h.set(qn('r:id'),p.part.relate_to(next(links),RT.HYPERLINK,is_external=True));h.append(p.add_run(t)._r);p._p.append(h);p.add_run(b)
  else:p.add_run(line)
 doc.save('Hyperbloom-'+lang+'.docx')
