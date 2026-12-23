package typechecker

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInductiveNonParametric(t *testing.T) {
	t.Run("Empty (0 constructors)", func(t *testing.T) {
		ctx := EmptyContext()
		empty := Inductive{
			Name: "Empty",
		}
		require.NoError(t, empty.Register(ctx))

		emptyType, err := ctx.GetGlobal("Empty")
		require.NoError(t, err)
		require.True(t, Type{}.Equals(emptyType), "got %v", emptyType)

		recType, err := ctx.GetGlobal("Empty.rec")
		require.NoError(t, err)
		require.NoError(t, recType.HasType(ctx, Type{}), "recursor type must be well-typed: %v", recType)

		// Empty.rec : Pi.P: (Empty -> Type) (Pi.e: Empty (P e))
		wantRec := Pi{
			Domain: Pi{Domain: Atom{"Empty"}, Codomain: Type{}},
			Codomain: Pi{
				Domain:   Atom{"Empty"},
				Codomain: App{Fn: Variable{1}, Argument: Variable{0}},
			},
		}
		require.True(t, wantRec.Equals(recType), "expected %v, got %v", wantRec, recType)

		// Proof: given P : Empty -> Type and e : Empty, Empty.rec P e : P e
		proofCtx := ctx.Copy().
			AddGlobal("P", Pi{Atom{"Empty"}, Type{}}).
			AddGlobal("e", Atom{"Empty"})
		proof := App{App{Atom{"Empty.rec"}, Atom{"P"}}, Atom{"e"}}
		require.NoError(t, proof.HasType(proofCtx, App{Atom{"P"}, Atom{"e"}}))
	})

	t.Run("Unit (1 nullary constructor)", func(t *testing.T) {
		ctx := EmptyContext()
		unit := Inductive{
			Name: "Unit",
			Constructors: []Constructor{
				{Name: "tt", Type: Atom{"Unit"}},
			},
		}
		require.NoError(t, unit.Register(ctx))

		ttType, err := ctx.GetGlobal("tt")
		require.NoError(t, err)
		require.True(t, Atom{"Unit"}.Equals(ttType), "got %v", ttType)

		recType, err := ctx.GetGlobal("Unit.rec")
		require.NoError(t, err)
		require.NoError(t, recType.HasType(ctx, Type{}), "recursor type must be well-typed: %v", recType)

		// Unit.rec : Pi.P: (Unit -> Type) (P tt -> Pi.u: Unit (P u))
		wantRec := Pi{
			Domain: Pi{Domain: Atom{"Unit"}, Codomain: Type{}},
			Codomain: Pi{
				Domain: App{Fn: Variable{0}, Argument: Atom{"tt"}},
				Codomain: Pi{
					Domain:   Atom{"Unit"},
					Codomain: App{Fn: Variable{2}, Argument: Variable{0}},
				},
			},
		}
		require.True(t, wantRec.Equals(recType), "expected %v, got %v", wantRec, recType)

		proofCtx := ctx.Copy().
			AddGlobal("P", Pi{Atom{"Unit"}, Type{}}).
			AddGlobal("ptt", App{Atom{"P"}, Atom{"tt"}}).
			AddGlobal("u", Atom{"Unit"})
		proof := App{App{App{Atom{"Unit.rec"}, Atom{"P"}}, Atom{"ptt"}}, Atom{"u"}}
		require.NoError(t, proof.HasType(proofCtx, App{Atom{"P"}, Atom{"u"}}))
	})

	t.Run("Bool (2 nullary constructors, custom recursor name)", func(t *testing.T) {
		ctx := EmptyContext()
		boolInd := Inductive{
			Name:         "Bool",
			RecursorName: "bool_ind",
			Constructors: []Constructor{
				{Name: "true", Type: Atom{"Bool"}},
				{Name: "false", Type: Atom{"Bool"}},
			},
		}
		require.NoError(t, boolInd.Register(ctx))

		_, err := ctx.GetGlobal("Bool.rec")
		require.ErrorIs(t, err, ErrUndefinedGlobal)

		recType, err := ctx.GetGlobal("bool_ind")
		require.NoError(t, err)
		require.NoError(t, recType.HasType(ctx, Type{}), "recursor type must be well-typed: %v", recType)

		// bool_ind : Pi.P: (Bool -> Type) (P true -> P false -> Pi.b: Bool (P b))
		wantRec := Pi{
			Domain: Pi{Domain: Atom{"Bool"}, Codomain: Type{}},
			Codomain: Pi{
				Domain: App{Fn: Variable{0}, Argument: Atom{"true"}},
				Codomain: Pi{
					Domain: App{Fn: Variable{1}, Argument: Atom{"false"}},
					Codomain: Pi{
						Domain:   Atom{"Bool"},
						Codomain: App{Fn: Variable{3}, Argument: Variable{0}},
					},
				},
			},
		}
		require.True(t, wantRec.Equals(recType), "expected %v, got %v", wantRec, recType)

		proofCtx := ctx.Copy().
			AddGlobal("P", Pi{Atom{"Bool"}, Type{}}).
			AddGlobal("pt", App{Atom{"P"}, Atom{"true"}}).
			AddGlobal("pf", App{Atom{"P"}, Atom{"false"}}).
			AddGlobal("b", Atom{"Bool"})
		proof := App{App{App{App{Atom{"bool_ind"}, Atom{"P"}}, Atom{"pt"}}, Atom{"pf"}}, Atom{"b"}}
		require.NoError(t, proof.HasType(proofCtx, App{Atom{"P"}, Atom{"b"}}))
	})

	t.Run("Nat (recursive constructor)", func(t *testing.T) {
		ctx := EmptyContext()
		nat := Inductive{
			Name: "Nat",
			Constructors: []Constructor{
				{Name: "zero", Type: Atom{"Nat"}},
				{Name: "succ", Type: Pi{Domain: Atom{"Nat"}, Codomain: Atom{"Nat"}}},
			},
		}
		require.NoError(t, nat.Register(ctx))

		zeroType, err := ctx.GetGlobal("zero")
		require.NoError(t, err)
		require.True(t, Atom{"Nat"}.Equals(zeroType))

		succType, err := ctx.GetGlobal("succ")
		require.NoError(t, err)
		require.True(t, Pi{Atom{"Nat"}, Atom{"Nat"}}.Equals(succType))

		recType, err := ctx.GetGlobal("Nat.rec")
		require.NoError(t, err)
		require.NoError(t, recType.HasType(ctx, Type{}), "recursor type must be well-typed: %v", recType)

		// Nat.rec : Pi.P: (Nat -> Type) (
		//     P zero ->
		//     (Pi.n: Nat (P n -> P (succ n))) ->
		//     Pi.n: Nat (P n)
		// )
		wantRec := Pi{
			Domain: Pi{Domain: Atom{"Nat"}, Codomain: Type{}},
			Codomain: Pi{
				Domain: App{Fn: Variable{0}, Argument: Atom{"zero"}},
				Codomain: Pi{
					Domain: Pi{
						Domain: Atom{"Nat"},
						Codomain: Pi{
							Domain:   App{Fn: Variable{2}, Argument: Variable{0}},
							Codomain: App{Fn: Variable{3}, Argument: App{Fn: Atom{"succ"}, Argument: Variable{1}}},
						},
					},
					Codomain: Pi{
						Domain:   Atom{"Nat"},
						Codomain: App{Fn: Variable{3}, Argument: Variable{0}},
					},
				},
			},
		}
		require.True(t, wantRec.Equals(recType), "expected %v, got %v", wantRec, recType)

		// Use Nat.rec to prove Pi.n: Nat (P n) from base : P zero and step : Pi.n: Nat (P n -> P (succ n))
		proofCtx := ctx.Copy().
			AddGlobal("P", Pi{Atom{"Nat"}, Type{}}).
			AddGlobal("base", App{Atom{"P"}, Atom{"zero"}}).
			AddGlobal("step", Pi{
				Domain: Atom{"Nat"},
				Codomain: Pi{
					Domain:   App{Atom{"P"}, Variable{0}},
					Codomain: App{Atom{"P"}, App{Atom{"succ"}, Variable{1}}},
				},
			})

		target := Pi{Atom{"Nat"}, App{Atom{"P"}, Variable{0}}}
		proof := Lambda{
			Body: App{
				App{App{App{Atom{"Nat.rec"}, Atom{"P"}}, Atom{"base"}}, Atom{"step"}},
				Variable{0},
			},
		}
		require.NoError(t, proof.HasType(proofCtx, target))
	})

	t.Run("Binary Tree (multiple recursive arguments)", func(t *testing.T) {
		ctx := EmptyContext()
		tree := Inductive{
			Name: "Tree",
			Constructors: []Constructor{
				{Name: "leaf", Type: Atom{"Tree"}},
				{
					Name: "node",
					Type: Pi{
						Domain: Atom{"Tree"},
						Codomain: Pi{
							Domain:   Atom{"Tree"},
							Codomain: Atom{"Tree"},
						},
					},
				},
			},
		}
		require.NoError(t, tree.Register(ctx))

		recType, err := ctx.GetGlobal("Tree.rec")
		require.NoError(t, err)
		require.NoError(t, recType.HasType(ctx, Type{}), "recursor type must be well-typed: %v", recType)

		// Tree.rec : Pi.P: (Tree -> Type) (
		//     P leaf ->
		//     (Pi.l: Tree (Pi.r: Tree (P l -> P r -> P (node l r)))) ->
		//     Pi.t: Tree (P t)
		// )
		wantRec := Pi{
			Domain: Pi{Domain: Atom{"Tree"}, Codomain: Type{}},
			Codomain: Pi{
				Domain: App{Fn: Variable{0}, Argument: Atom{"leaf"}},
				Codomain: Pi{
					Domain: Pi{
						Domain: Atom{"Tree"},
						Codomain: Pi{
							Domain: Atom{"Tree"},
							Codomain: Pi{
								// Under [P, leafBranch, l, r]: P=#3, l=#1, r=#0
								Domain: App{Fn: Variable{3}, Argument: Variable{1}},
								Codomain: Pi{
									// Under [P, leafBranch, l, r, ihl]: P=#4, l=#2, r=#1
									Domain: App{Fn: Variable{4}, Argument: Variable{1}},
									// Under [P, leafBranch, l, r, ihl, ihr]: P=#5, l=#3, r=#2
									Codomain: App{
										Fn: Variable{5},
										Argument: App{
											Fn:       App{Fn: Atom{"node"}, Argument: Variable{3}},
											Argument: Variable{2},
										},
									},
								},
							},
						},
					},
					Codomain: Pi{
						Domain:   Atom{"Tree"},
						Codomain: App{Fn: Variable{3}, Argument: Variable{0}},
					},
				},
			},
		}
		require.True(t, wantRec.Equals(recType), "expected %v, got %v", wantRec, recType)
	})
}

func TestInductiveParametric(t *testing.T) {
	t.Run("Option (1 type parameter, non-recursive)", func(t *testing.T) {
		ctx := EmptyContext()
		option := Inductive{
			Name:   "Option",
			Params: []Expr{Type{}},
			Constructors: []Constructor{
				{
					Name: "none",
					// Under [A : Type]: Option A
					Type: App{Fn: Atom{"Option"}, Argument: Variable{0}},
				},
				{
					Name: "some",
					// Under [A : Type]: A -> Option A
					Type: Pi{
						Domain:   Variable{0},
						Codomain: App{Fn: Atom{"Option"}, Argument: Variable{1}},
					},
				},
			},
		}
		require.NoError(t, option.Register(ctx))

		optType, err := ctx.GetGlobal("Option")
		require.NoError(t, err)
		require.True(t, Pi{Type{}, Type{}}.Equals(optType), "got %v", optType)

		noneType, err := ctx.GetGlobal("none")
		require.NoError(t, err)
		wantNone := Pi{Type{}, App{Atom{"Option"}, Variable{0}}}
		require.True(t, wantNone.Equals(noneType), "expected %v, got %v", wantNone, noneType)

		someType, err := ctx.GetGlobal("some")
		require.NoError(t, err)
		wantSome := Pi{Type{}, Pi{Variable{0}, App{Atom{"Option"}, Variable{1}}}}
		require.True(t, wantSome.Equals(someType), "expected %v, got %v", wantSome, someType)

		recType, err := ctx.GetGlobal("Option.rec")
		require.NoError(t, err)
		require.NoError(t, recType.HasType(ctx, Type{}), "recursor type must be well-typed: %v", recType)

		// Option.rec : Pi.A: Type (
		//   Pi.P: (Option A -> Type) (
		//     P (none A) ->
		//     (Pi.x: A (P (some A x))) ->
		//     Pi.o: Option A (P o)
		//   )
		// )
		wantRec := Pi{
			Domain: Type{},
			Codomain: Pi{
				Domain: Pi{Domain: App{Atom{"Option"}, Variable{0}}, Codomain: Type{}},
				Codomain: Pi{
					// Under [A, P]: A=#1, P=#0
					Domain: App{Variable{0}, App{Atom{"none"}, Variable{1}}},
					Codomain: Pi{
						// Under [A, P, noneBr]: A=#2, P=#1
						Domain: Pi{
							Domain: Variable{2},
							// Under [A, P, noneBr, x]: A=#3, P=#2, x=#0
							Codomain: App{
								Variable{2},
								App{App{Atom{"some"}, Variable{3}}, Variable{0}},
							},
						},
						Codomain: Pi{
							// Under [A, P, noneBr, someBr]: A=#3, P=#2
							Domain:   App{Atom{"Option"}, Variable{3}},
							Codomain: App{Variable{3}, Variable{0}},
						},
					},
				},
			},
		}
		require.True(t, wantRec.Equals(recType), "expected %v, got %v", wantRec, recType)
	})

	t.Run("List (1 type parameter, recursive)", func(t *testing.T) {
		ctx := EmptyContext()
		list := Inductive{
			Name:   "List",
			Params: []Expr{Type{}},
			Constructors: []Constructor{
				{
					Name: "nil",
					// Under [A : Type]: List A
					Type: App{Atom{"List"}, Variable{0}},
				},
				{
					Name: "cons",
					// Under [A : Type]: A -> List A -> List A
					Type: Pi{
						Domain: Variable{0},
						Codomain: Pi{
							Domain:   App{Atom{"List"}, Variable{1}},
							Codomain: App{Atom{"List"}, Variable{2}},
						},
					},
				},
			},
		}
		require.NoError(t, list.Register(ctx))

		recType, err := ctx.GetGlobal("List.rec")
		require.NoError(t, err)
		require.NoError(t, recType.HasType(ctx, Type{}), "recursor type must be well-typed: %v", recType)

		// List.rec : Pi.A: Type (
		//   Pi.P: (List A -> Type) (
		//     P (nil A) ->
		//     (Pi.x: A (Pi.xs: List A (P xs -> P (cons A x xs)))) ->
		//     Pi.l: List A (P l)
		//   )
		// )
		wantRec := Pi{
			Domain: Type{},
			Codomain: Pi{
				Domain: Pi{Domain: App{Atom{"List"}, Variable{0}}, Codomain: Type{}},
				Codomain: Pi{
					Domain: App{Variable{0}, App{Atom{"nil"}, Variable{1}}},
					Codomain: Pi{
						Domain: Pi{
							// Under [A, P, nilBr]: A=#2
							Domain: Variable{2},
							Codomain: Pi{
								// Under [A, P, nilBr, x]: A=#3
								Domain: App{Atom{"List"}, Variable{3}},
								Codomain: Pi{
									// Under [A, P, nilBr, x, xs]: A=#4, P=#3, x=#1, xs=#0
									Domain: App{Variable{3}, Variable{0}},
									// Under [A, P, nilBr, x, xs, ih]: A=#5, P=#4, x=#2, xs=#1
									Codomain: App{
										Variable{4},
										App{
											App{
												App{Atom{"cons"}, Variable{5}},
												Variable{2},
											},
											Variable{1},
										},
									},
								},
							},
						},
						Codomain: Pi{
							Domain:   App{Atom{"List"}, Variable{3}},
							Codomain: App{Variable{3}, Variable{0}},
						},
					},
				},
			},
		}
		require.True(t, wantRec.Equals(recType), "expected %v, got %v", wantRec, recType)
	})

	t.Run("Either (2 type parameters)", func(t *testing.T) {
		ctx := EmptyContext()
		either := Inductive{
			Name:   "Either",
			Params: []Expr{Type{}, Type{}},
			Constructors: []Constructor{
				{
					Name: "left",
					// Under [A : Type, B : Type]: A -> Either A B
					Type: Pi{
						Domain:   Variable{1},
						Codomain: App{App{Atom{"Either"}, Variable{2}}, Variable{1}},
					},
				},
				{
					Name: "right",
					// Under [A : Type, B : Type]: B -> Either A B
					Type: Pi{
						Domain:   Variable{0},
						Codomain: App{App{Atom{"Either"}, Variable{2}}, Variable{1}},
					},
				},
			},
		}
		require.NoError(t, either.Register(ctx))

		eitherType, err := ctx.GetGlobal("Either")
		require.NoError(t, err)
		require.True(t, Pi{Type{}, Pi{Type{}, Type{}}}.Equals(eitherType))

		recType, err := ctx.GetGlobal("Either.rec")
		require.NoError(t, err)
		require.NoError(t, recType.HasType(ctx, Type{}), "recursor type must be well-typed: %v", recType)
	})

	t.Run("Dependent parameter (Box A x)", func(t *testing.T) {
		ctx := EmptyContext()
		box := Inductive{
			Name: "Box",
			// Params: A : Type, x : A
			Params: []Expr{Type{}, Variable{0}},
			Constructors: []Constructor{
				{
					Name: "mkBox",
					// Under [A : Type, x : A]: Box A x
					Type: App{App{Atom{"Box"}, Variable{1}}, Variable{0}},
				},
			},
		}
		require.NoError(t, box.Register(ctx))

		boxType, err := ctx.GetGlobal("Box")
		require.NoError(t, err)
		wantBox := Pi{Type{}, Pi{Variable{0}, Type{}}}
		require.True(t, wantBox.Equals(boxType), "expected %v, got %v", wantBox, boxType)

		recType, err := ctx.GetGlobal("Box.rec")
		require.NoError(t, err)
		require.NoError(t, recType.HasType(ctx, Type{}), "recursor type must be well-typed: %v", recType)
	})
}

func TestInductiveValidationErrors(t *testing.T) {
	t.Run("duplicate inductive type name", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("Nat", Type{})
		nat := Inductive{Name: "Nat"}
		require.Error(t, nat.Register(ctx))
	})

	t.Run("invalid parameter (not a Type)", func(t *testing.T) {
		ctx := EmptyContext().
			AddGlobal("Nat", Type{}).
			AddGlobal("zero", Atom{"Nat"})
		bad := Inductive{
			Name:   "BadParam",
			Params: []Expr{Atom{"zero"}},
		}
		require.Error(t, bad.Register(ctx))
	})

	t.Run("constructor type is not well-typed", func(t *testing.T) {
		ctx := EmptyContext()
		bad := Inductive{
			Name: "BadCtorType",
			Constructors: []Constructor{
				{Name: "mk", Type: Atom{"UnknownType"}},
			},
		}
		require.Error(t, bad.Register(ctx))
	})

	t.Run("constructor does not return the inductive type", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("Other", Type{})
		bad := Inductive{
			Name: "BadRet",
			Constructors: []Constructor{
				{Name: "mk", Type: Atom{"Other"}},
			},
		}
		require.Error(t, bad.Register(ctx))
	})

	t.Run("constructor with args does not return the inductive type", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("Other", Type{})
		bad := Inductive{
			Name: "BadRetPi",
			Constructors: []Constructor{
				{Name: "mk", Type: Pi{Atom{"BadRetPi"}, Atom{"Other"}}},
			},
		}
		require.Error(t, bad.Register(ctx))
	})

	t.Run("duplicate constructor name", func(t *testing.T) {
		ctx := EmptyContext()
		bad := Inductive{
			Name: "DupCtor",
			Constructors: []Constructor{
				{Name: "mk", Type: Atom{"DupCtor"}},
				{Name: "mk", Type: Atom{"DupCtor"}},
			},
		}
		require.Error(t, bad.Register(ctx))
	})

	t.Run("constructor name collides with existing global", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("existing", Type{})
		bad := Inductive{
			Name: "CollideGlobal",
			Constructors: []Constructor{
				{Name: "existing", Type: Atom{"CollideGlobal"}},
			},
		}
		require.Error(t, bad.Register(ctx))
	})

	t.Run("recursor name collides with existing global", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("taken_rec", Type{})
		bad := Inductive{
			Name:         "CollideRec",
			RecursorName: "taken_rec",
		}
		require.Error(t, bad.Register(ctx))
	})

	t.Run("failed registration does not leave partial globals in context", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("Other", Type{})
		bad := Inductive{
			Name: "Rollback",
			Constructors: []Constructor{
				{Name: "good", Type: Atom{"Rollback"}},
				{Name: "bad", Type: Atom{"Other"}},
			},
		}
		require.Error(t, bad.Register(ctx))

		_, err := ctx.GetGlobal("Rollback")
		require.ErrorIs(t, err, ErrUndefinedGlobal, "failed Register should not leave inductive type in context")
		_, err = ctx.GetGlobal("good")
		require.ErrorIs(t, err, ErrUndefinedGlobal, "failed Register should not leave constructors in context")
	})

	t.Run("higher-order recursive constructor argument rejected", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("Nat", Type{})
		infTree := Inductive{
			Name: "InfTree",
			Constructors: []Constructor{
				{Name: "ileaf", Type: Atom{"InfTree"}},
				{
					Name: "ibranch",
					Type: Pi{
						Domain:   Pi{Domain: Atom{"Nat"}, Codomain: Atom{"InfTree"}},
						Codomain: Atom{"InfTree"},
					},
				},
			},
		}
		err := infTree.Register(ctx)
		require.Error(t, err)
		require.Contains(t, err.Error(), "higher-order")
	})
}

func TestInductiveStrictPositivity(t *testing.T) {
	t.Run("direct negative occurrence rejected: (Bad -> Nat) -> Bad", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("Nat", Type{})
		bad := Inductive{
			Name: "Bad",
			Constructors: []Constructor{
				{
					Name: "mkBad",
					Type: Pi{
						Domain:   Pi{Atom{"Bad"}, Atom{"Nat"}},
						Codomain: Atom{"Bad"},
					},
				},
			},
		}
		err := bad.Register(ctx)
		require.Error(t, err)
		require.Contains(t, err.Error(), "strictly positive")
	})

	t.Run("double negative (non-strictly positive) rejected: ((Bad -> Nat) -> Nat) -> Bad", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("Nat", Type{})
		bad := Inductive{
			Name: "Bad",
			Constructors: []Constructor{
				{
					Name: "mkBad",
					Type: Pi{
						Domain: Pi{
							Domain:   Pi{Atom{"Bad"}, Atom{"Nat"}},
							Codomain: Atom{"Nat"},
						},
						Codomain: Atom{"Bad"},
					},
				},
			},
		}
		err := bad.Register(ctx)
		require.Error(t, err)
		require.Contains(t, err.Error(), "strictly positive")
	})

	t.Run("inductive type applied as argument to type family rejected: F Bad -> Bad", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("F", Pi{Type{}, Type{}})
		bad := Inductive{
			Name: "Bad",
			Constructors: []Constructor{
				{
					Name: "mkBad",
					Type: Pi{
						Domain:   App{Atom{"F"}, Atom{"Bad"}},
						Codomain: Atom{"Bad"},
					},
				},
			},
		}
		err := bad.Register(ctx)
		require.Error(t, err)
		require.Contains(t, err.Error(), "strictly positive")
	})

	t.Run("inductive type nested inside recursive argument of itself rejected: Bad (Bad A) -> Bad A", func(t *testing.T) {
		ctx := EmptyContext()
		bad := Inductive{
			Name:   "Bad",
			Params: []Expr{Type{}},
			Constructors: []Constructor{
				{
					Name: "mkBad",
					// Under [A : Type]: Bad (Bad A) -> Bad A
					Type: Pi{
						Domain:   App{Atom{"Bad"}, App{Atom{"Bad"}, Variable{0}}},
						Codomain: App{Atom{"Bad"}, Variable{1}},
					},
				},
			},
		}
		err := bad.Register(ctx)
		require.Error(t, err)
		require.Contains(t, err.Error(), "strictly positive")
	})
}

func TestInductiveHelpers(t *testing.T) {
	t.Run("isStrictlyPositive", func(t *testing.T) {
		ctx := EmptyContext()
		X := Atom{"X"}
		A := Atom{"A"}
		F := Atom{"F"}

		require.True(t, isStrictlyPositive(ctx, A, X))
		require.True(t, isStrictlyPositive(ctx, X, X))
		require.True(t, isStrictlyPositive(ctx, App{X, A}, X))
		require.True(t, isStrictlyPositive(ctx, Pi{A, X}, X))
		require.True(t, isStrictlyPositive(ctx, Pi{A, Pi{A, App{X, A}}}, X))

		require.False(t, isStrictlyPositive(ctx, Pi{X, A}, X))
		require.False(t, isStrictlyPositive(ctx, Pi{Pi{X, A}, A}, X))
		require.False(t, isStrictlyPositive(ctx, App{F, X}, X))
		require.False(t, isStrictlyPositive(ctx, App{X, X}, X))
		require.False(t, isStrictlyPositive(ctx, Pi{A, App{F, X}}, X))
	})

	t.Run("unfoldPi and createNestedPi", func(t *testing.T) {
		A, B, C := Atom{"A"}, Atom{"B"}, Atom{"C"}
		nested := createNestedPi([]Expr{A, B}, C)
		require.True(t, Pi{A, Pi{B, C}}.Equals(nested))

		domains, ret := unfoldPi(nested)
		require.Len(t, domains, 2)
		require.True(t, A.Equals(domains[0]))
		require.True(t, B.Equals(domains[1]))
		require.True(t, C.Equals(ret))

		emptyDomains, retOnly := unfoldPi(C)
		require.Empty(t, emptyDomains)
		require.True(t, C.Equals(retOnly))
	})

	t.Run("unfoldApp and applyVars", func(t *testing.T) {
		fn := Atom{"f"}
		applied := applyVars(fn, 3, 1)
		// f #3 #2 #1
		want := App{App{App{fn, Variable{3}}, Variable{2}}, Variable{1}}
		require.True(t, want.Equals(applied), "expected %v, got %v", want, applied)

		head, args := unfoldApp(applied)
		require.True(t, fn.Equals(head))
		require.Len(t, args, 3)
	})

	t.Run("occurs", func(t *testing.T) {
		ctx := EmptyContext()
		X := Atom{"X"}
		A := Atom{"A"}

		require.True(t, occurs(ctx, X, X))
		require.True(t, occurs(ctx, X, Pi{A, App{Atom{"F"}, X}}))
		require.False(t, occurs(ctx, X, Pi{A, A}))
	})
}
