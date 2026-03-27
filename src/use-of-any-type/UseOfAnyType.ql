/**
 * @name Usage of the 'any' type
 * @description Highlights occurrences where the 'any' type is used in Go code.
 * @kind problem
 * @problem.severity warning
 * @precision high
 * @id go/any-type-used
 * @tags correctness
 *       maintainability
 *       readability
 */


import go 

from TypeName t 
where  t.getTarget().getName() = "any"
select t, "Use of type $@ bypasses static type checking.", t, t.getTarget().getName()