package com.keremkalyoncu.ozevpn.core

import androidx.annotation.StringRes

/** A failure with a sentence for the user; [detail] goes to the log only. */
class TunnelException(
    @StringRes val userMessage: Int,
    detail: String,
    cause: Throwable? = null,
) : Exception(detail, cause)
