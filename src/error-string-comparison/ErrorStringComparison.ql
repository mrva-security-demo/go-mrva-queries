/**
 * @name Error checked by string comparison instead of errors.Is/As
 * @description Comparing error strings with == or strings.Contains is fragile and breaks
 *              when errors are wrapped. Use errors.Is or errors.As instead.
 * @kind path-problem
 * @problem.severity warning
 * @precision medium
 * @id go/error-string-comparison
 * @tags reliability
 *       correctness
 *       error-handling
 */

import go
import ErrorStringComparisonFlow::PathGraph

module ErrorStringComparisonConfig implements DataFlow::ConfigSig {
  predicate isSource(DataFlow::Node source) {
    // Source: an error-typed result of a function call
    exists(DataFlow::CallNode call |
      source = call.getResult(_) and
      source.getType() instanceof ErrorType
    )
  }

  predicate isSink(DataFlow::Node sink) {
    // Sink: an error whose .Error() result is used in a string comparison
    exists(DataFlow::MethodCallNode errCall |
      errCall.getTarget().getName() = "Error" and
      errCall.getNumArgument() = 0 and
      sink = errCall.getReceiver() and
      sink.getType() instanceof ErrorType and
      (
        // .Error() result used in == or != comparison
        exists(EqualityTestExpr eq |
          eq.getAnOperand() = errCall.getResult().asExpr()
        )
        or
        // .Error() result passed to strings.Contains/HasPrefix/HasSuffix
        exists(DataFlow::CallNode strCall |
          strCall.getTarget()
              .hasQualifiedName("strings",
                ["Contains", "HasPrefix", "HasSuffix", "EqualFold", "Compare"]) and
          strCall.getAnArgument().asExpr() = errCall.getResult().asExpr()
        )
      )
    )
  }
}

module ErrorStringComparisonFlow = TaintTracking::Global<ErrorStringComparisonConfig>;

from ErrorStringComparisonFlow::PathNode source, ErrorStringComparisonFlow::PathNode sink
where ErrorStringComparisonFlow::flowPath(source, sink)
select sink.getNode(), source, sink,
  "Error returned by $@ is checked by $@.",
  source.getNode(), source.getNode().toString(), sink.getNode(), "string comparison"
