/**
 * @name Result variable with interface type
 * @description Highlights result variable declarations where the type is an interface.
 * @kind problem
 * @problem.severity warning
 * @precision high
 * @id go/interface-returned
 * @tags correctness
 *       readability
 *       maintainability
 */


import go 

from  ResultVariableDecl rvd
where rvd.getType().getUnderlyingType() instanceof InterfaceType
select rvd, "The function returns an $@.",  rvd, "interface type"

