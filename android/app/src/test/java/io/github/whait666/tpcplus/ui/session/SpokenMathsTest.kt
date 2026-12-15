package io.github.whait666.tpcplus.ui.session

import org.junit.Assert.assertEquals
import org.junit.Test

class SpokenMathsTest {
    private fun says(written: String, spoken: String) = assertEquals(spoken, spokenMaths(written))

    @Test
    fun fractionsAreReadByName() {
        says("O 5/8 fica como está.", "O 5 oitavos fica como está.")
        says("1/2, 3/2, 2/3 e 1/4", "1 meio, 3 meios, 2 terços e 1 quarto")
        says("7/12 e 1/20", "7 12 avos e 1 20 avos")
    }

    @Test
    fun operationsAreReadInWords() {
        says("Calcula: 5/8 − 1/4", "Calcula: 5 oitavos menos 1 quarto")
        says("40 ÷ 5 = 8", "40 a dividir por 5 é igual a 8")
        says("Quanto é 3 × 7?", "Quanto é 3 vezes 7?")
        says("3 + 5 + 1", "3 mais 5 mais 1")
    }

    @Test
    fun theMissingNumberIsAQuestion() {
        says("3 × ? = 12.", "3 vezes quanto é igual a 12.")
        says("Completa: 2/3 = ?/12", "Completa: 2 terços é igual a quanto sobre 12")
    }
}
