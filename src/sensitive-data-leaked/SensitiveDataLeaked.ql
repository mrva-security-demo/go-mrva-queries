/**
 * @name Sensitive data leaked to log output
 * @description Sensitive data such as credentials, tokens, or PII flows to logging functions, potentially exposing it in log output.
 * @kind path-problem
 * @problem.severity error
 * @security-severity 7.5
 * @precision medium
 * @id go/sensitive-data-leaked
 * @tags security
 *       external/cwe/cwe-532
 *       external/cwe/cwe-200
 */
import MyFlow::PathGraph
import go 
import MyFlow::PathGraph

module MyFlowConfiguration implements DataFlow::ConfigSig {
  predicate isSource(DataFlow::Node source) {
    exists(Variable v, Write w |
      v.getName().regexpMatch("(?i).*(password|passwd|secret|token|api_?key|credential|private_?key|auth).*") and
      w = v.getAWrite() and
      w.writes(v, source)
    )
  }

  predicate isSink(DataFlow::Node sink) {
    exists(Function fn |
      (
        // Standard library log package
        fn.hasQualifiedName("log", ["Print", "Println", "Printf", "Fatal", "Fatalf", "Fatalln", "Panic", "Panicf", "Panicln"]) or
        // fmt print functions (often used for logging)
        fn.hasQualifiedName("fmt", ["Print", "Println", "Printf", "Fprint", "Fprintln", "Fprintf", "Sprint", "Sprintf", "Sprintln"]) or
        // Logrus
        fn.hasQualifiedName("github.com/sirupsen/logrus", ["Info", "Infof", "Infoln", "Debug", "Debugf", "Debugln", "Warn", "Warnf", "Warnln", "Error", "Errorf", "Errorln", "Fatal", "Fatalf", "Fatalln", "Print", "Printf", "Println"]) or
        // Zap
        fn.hasQualifiedName("go.uber.org/zap", ["Any", "String", "ByteString"]) or
        // Zerolog
        fn.hasQualifiedName("github.com/rs/zerolog", ["Msg", "Msgf", "Str"])
      ) and
      sink = fn.getACall().getAnArgument()
    )
  }
}

module MyFlow = TaintTracking::Global<MyFlowConfiguration>;

from MyFlow::PathNode source, MyFlow::PathNode sink
where MyFlow::flowPath(source, sink)
select sink.getNode(), source, sink,
  "Sensitive data from $@ is written to $@.",
  source.getNode(), source.getNode().toString(), sink.getNode(), "log output"