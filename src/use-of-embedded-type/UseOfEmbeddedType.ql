/**
 * @name Detect Go type embedding
 * @description Flags struct fields that are embedded types
 * @kind problem
 * @problem.severity recommendation
 * @precision high
 * @id embedded-type
 */



import go 

from EmbeddedFieldDecl f
select f, "This field uses type embedding."