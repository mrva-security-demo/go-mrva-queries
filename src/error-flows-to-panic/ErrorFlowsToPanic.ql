/**
 * @name Error flows to panic
 * @description An error value flows to a panic call, which may crash the program unexpectedly instead of handling the error gracefully.
 * @kind path-problem
 * @problem.severity warning
 * @precision medium
 * @id go/error-flows-to-panic
 * @tags reliability
 *       correctness
 *       error-handling
 */

import go
import ErrorFlowsToPanicFlow::PathGraph

module ErrorFlowsToPanicConfig implements DataFlow::ConfigSig {
  predicate isSource(DataFlow::Node source) {
    // Source: a result of a function call that has error type
    exists(DataFlow::CallNode call |
      source = call.getResult(_) and
      source.getType() instanceof ErrorType
    )
  }

  predicate isSink(DataFlow::Node sink) {
    // Sink: an argument to the builtin panic function
    exists(DataFlow::CallNode call |
      call.getTarget() = Builtin::panic() and
      sink = call.getAnArgument()
    )
  }

  predicate isAdditionalFlowStep(DataFlow::Node pred, DataFlow::Node succ) {
    // Taint flows from an error-typed receiver through any method call to its result
    exists(DataFlow::MethodCallNode call |
      pred = call.getReceiver() and
      pred.getType() instanceof ErrorType and
      succ = call.getResult()
    )
  }
}

module ErrorFlowsToPanicFlow = TaintTracking::Global<ErrorFlowsToPanicConfig>;

from ErrorFlowsToPanicFlow::PathNode source, ErrorFlowsToPanicFlow::PathNode sink
where ErrorFlowsToPanicFlow::flowPath(source, sink)
select sink.getNode(), source, sink,
  "Error value from $@ is passed to a $@ call.",
  source.getNode(), source.getNode().toString(), sink, "`panic`"