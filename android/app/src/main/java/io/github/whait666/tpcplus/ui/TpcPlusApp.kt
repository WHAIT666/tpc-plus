package io.github.whait666.tpcplus.ui

import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import io.github.whait666.tpcplus.AppContainer
import io.github.whait666.tpcplus.ui.home.HomeScreen
import io.github.whait666.tpcplus.ui.home.HomeUiState
import io.github.whait666.tpcplus.ui.home.HomeViewModel
import io.github.whait666.tpcplus.ui.pairing.PairingScreen
import io.github.whait666.tpcplus.ui.pairing.PairingViewModel

/**
 * The app's root: pairing until the device has a token, then home. If the
 * server stops recognising the token (the device was revoked), the token
 * is dropped and pairing starts again.
 */
@Composable
fun TpcPlusApp(container: AppContainer) {
    var paired by rememberSaveable { mutableStateOf(container.tokens.read() != null) }

    if (!paired) {
        val vm = viewModel { PairingViewModel(container.api, container.tokens) }
        val state by vm.state.collectAsStateWithLifecycle()
        LaunchedEffect(state.paired) { if (state.paired) paired = true }
        PairingScreen(state = state, onCodeChange = vm::onCodeChange, onSubmit = vm::submit)
    } else {
        val vm = viewModel { HomeViewModel(container.api) }
        val state by vm.state.collectAsStateWithLifecycle()
        LaunchedEffect(state) {
            if (state is HomeUiState.Unpaired) {
                container.tokens.clear()
                paired = false
            }
        }
        HomeScreen(state = state, onRetry = vm::load)
    }
}
