package io.github.whait666.tpcplus.data.api

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

// Hand-written models for the parts of api/openapi.yaml the app uses.
// ContractTest checks every field name against the spec (ADR-017).

@Serializable
data class PairRequest(val code: String)

@Serializable
data class PairResponse(@SerialName("device_token") val deviceToken: String)

@Serializable
data class Skill(
    val id: String,
    val title: String,
    val levels: List<SkillLevel>,
)

@Serializable
data class SkillLevel(
    val level: Int,
    val description: String,
)

/** The contract's Error shape: `message` is safe to show to the child. */
@Serializable
data class ApiError(val error: ApiErrorBody)

@Serializable
data class ApiErrorBody(
    val code: String,
    val message: String,
)
