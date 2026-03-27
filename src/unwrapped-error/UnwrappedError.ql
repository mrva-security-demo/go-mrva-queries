/**
 * @name Unwrapped error returned
 * @description Returning an error without wrapping it loses context about where and why the error occurred, making debugging harder.
 * @kind path-problem
 * @problem.severity warning
 * @precision medium
 * @id go/unwrapped-error
 * @tags reliability
 *       correctness
 *       error-handling
 */

import go
import UnwrappedErrorFlow::PathGraph

module UnwrappedErrorConfig implements DataFlow::ConfigSig {
  predicate isSource(DataFlow::Node source) {
    // Source: a result of a function call that has error type
    exists(DataFlow::CallNode call |
      source = call.getResult(_) and
      source.getType() instanceof ErrorType
    )
  }

  predicate isSink(DataFlow::Node sink) {
    // Sink: an error-typed variable read that appears directly in a return statement
    exists(ReturnStmt ret, Variable v, Expr readExpr |
      readExpr = v.getARead().asExpr() and
      ret.getAnExpr() = readExpr and
      v.getType() instanceof ErrorType and
      sink.asExpr() = readExpr
    )
  }

}

module UnwrappedErrorFlow = TaintTracking::Global<UnwrappedErrorConfig>;

from UnwrappedErrorFlow::PathNode source, UnwrappedErrorFlow::PathNode sink
where
  UnwrappedErrorFlow::flowPath(source, sink) and
  source.getNode().getEnclosingCallable() = sink.getNode().getEnclosingCallable()
select sink.getNode(), source, sink,
  "Error from $@ is $@ without wrapping.",
  source.getNode(), source.getNode().toString(), sink.getNode(), "returned"

