package io.github.whait666.tpcplus.ui.pairing

import io.github.whait666.tpcplus.FakeApi
import io.github.whait666.tpcplus.FakeTokenStore
import io.github.whait666.tpcplus.data.ApiResult
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class PairingViewModelTest {
    private val dispatcher = StandardTestDispatcher()

    @Before
    fun setUp() = Dispatchers.setMain(dispatcher)

    @After
    fun tearDown() = Dispatchers.resetMain()

    @Test
    fun normalizesWhatIsTyped() {
        assertEquals("K7MX3Q", PairingViewModel.normalize("k7mx3q"))
        assertEquals("K7MX3Q", PairingViewModel.normalize(" k7-mx 3q "))
        assertEquals("ABC234", PairingViewModel.normalize("abc2345678")) // at most 6
        assertEquals("", PairingViewModel.normalize("IO01io")) // never in a code
    }

    @Test
    fun canSubmitOnlyWithSixCharacters() {
        val vm = PairingViewModel(FakeApi(), FakeTokenStore())
        vm.onCodeChange("K7MX3")
        assertFalse(vm.state.value.canSubmit)
        vm.onCodeChange("K7MX3Q")
        assertTrue(vm.state.value.canSubmit)
    }

    @Test
    fun pairingStoresTheToken() = runTest(dispatcher) {
        val api = FakeApi(pairResult = ApiResult.Success("the-token"))
        val tokens = FakeTokenStore()
        val vm = PairingViewModel(api, tokens)

        vm.onCodeChange("k7mx3q")
        vm.submit()
        assertTrue("busy while waiting", vm.state.value.busy)
        advanceUntilIdle()

        assertEquals(listOf("K7MX3Q"), api.pairedCodes)
        assertEquals("the-token", tokens.token)
        assertTrue(vm.state.value.paired)
        assertFalse(vm.state.value.busy)
    }

    @Test
    fun aRefusedCodeShowsTheServerMessage() = runTest(dispatcher) {
        val message = "Este código não funciona. Pode estar errado ou já ter expirado: pede um novo."
        val tokens = FakeTokenStore()
        val vm = PairingViewModel(FakeApi(pairResult = ApiResult.Failure(message, ApiResult.Kind.Unauthorized)), tokens)

        vm.onCodeChange("AAAAAA")
        vm.submit()
        advanceUntilIdle()

        assertEquals(message, vm.state.value.error)
        assertFalse(vm.state.value.paired)
        assertNull(tokens.token)

        // Typing again clears the error.
        vm.onCodeChange("AAAAA")
        assertNull(vm.state.value.error)
    }

    @Test
    fun submitIsIgnoredUntilTheCodeIsComplete() = runTest(dispatcher) {
        val api = FakeApi()
        val vm = PairingViewModel(api, FakeTokenStore())
        vm.onCodeChange("K7M")
        vm.submit()
        advanceUntilIdle()
        assertTrue(api.pairedCodes.isEmpty())
    }

    @Test
    fun aDoubleTapPairsOnce() = runTest(dispatcher) {
        val api = FakeApi()
        val vm = PairingViewModel(api, FakeTokenStore())
        vm.onCodeChange("K7MX3Q")
        vm.submit()
        vm.submit()
        advanceUntilIdle()
        assertEquals(1, api.pairedCodes.size)
    }
}
