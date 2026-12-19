package typechecker

func shift(amount, cutoff int, e Expr) Expr {
	switch v := e.(type) {
	case Variable:
		if v.Index >= cutoff {
			return Variable{Index: v.Index + amount}
		}
		return v
	case Lambda:
		return Lambda{Body: shift(amount, cutoff+1, v.Body)}
	case Pi:
		return Pi{
			Domain:   shift(amount, cutoff, v.Domain),
			Codomain: shift(amount, cutoff+1, v.Codomain),
		}
	case Sigma:
		return Sigma{
			First:  shift(amount, cutoff, v.First),
			Second: shift(amount, cutoff+1, v.Second),
		}
	case Let:
		var shiftedType Expr
		if v.Type != nil {
			shiftedType = shift(amount, cutoff, v.Type)
		}
		return Let{
			Type:  shiftedType,
			Value: shift(amount, cutoff, v.Value),
			Body:  shift(amount, cutoff+1, v.Body),
		}
	}

	return e.MapSubExprs(func(sub Expr) Expr {
		return shift(amount, cutoff, sub)
	})
}

func subst(target int, val Expr, e Expr) Expr {
	switch v := e.(type) {
	case Variable:
		if v.Index == target {
			return val
		}
		if v.Index > target {
			return Variable{Index: v.Index - 1}
		}
		return v
	case Lambda:
		return Lambda{Body: subst(target+1, shift(1, 0, val), v.Body)}
	case Pi:
		return Pi{
			Domain:   subst(target, val, v.Domain),
			Codomain: subst(target+1, shift(1, 0, val), v.Codomain),
		}
	case Sigma:
		return Sigma{
			First:  subst(target, val, v.First),
			Second: subst(target+1, shift(1, 0, val), v.Second),
		}
	case Let:
		var substType Expr
		if v.Type != nil {
			substType = subst(target, val, v.Type)
		}
		return Let{
			Type:  substType,
			Value: subst(target, val, v.Value),
			Body:  subst(target+1, shift(1, 0, val), v.Body),
		}
	}

	return e.MapSubExprs(func(sub Expr) Expr {
		return subst(target, val, sub)
	})
}

func usesVar(target int, e Expr) bool {
	if e == nil {
		return false
	}

	switch v := e.(type) {
	case Variable:
		return v.Index == target
	case Lambda:
		return usesVar(target+1, v.Body)
	case Pi:
		return usesVar(target, v.Domain) || usesVar(target+1, v.Codomain)
	case Sigma:
		return usesVar(target, v.First) || usesVar(target+1, v.Second)
	case Let:
		return usesVar(target, v.Type) || usesVar(target, v.Value) || usesVar(target+1, v.Body)
	}

	found := false
	e.MapSubExprs(func(sub Expr) Expr {
		if !found && usesVar(target, sub) {
			found = true
		}
		return sub
	})
	return found
}
