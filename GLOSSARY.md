# Meal Manager

Manages recipes, and plans what to eat under the rules of a diet.

## Language

**Recipe** (_recepta_):
Instructions and ingredients for preparing something to eat, for a stated number of servings. A deleted recipe is kept, hidden, and can be restored.
_Avoid_: Dish, formula

**Serving** (_ració_):
The share of a recipe that one person eats at one meal.
_Avoid_: Portion, helping

**Ingredient line** (_línia d'ingredient_):
How much of one ingredient a recipe needs, as a quantity in a unit.
_Avoid_: Recipe ingredient, component

**Unit** (_unitat de mesura_):
How an ingredient line measures its quantity: grams, kilograms, millilitres, litres, tablespoons (15 ml), teaspoons (5 ml), cups (250 ml) or pieces. Volumes become grams through the ingredient's density, and pieces through its weight per piece.
_Avoid_: Measure, measurement

**Ingredient** (_ingredient_):
A food in the shared catalogue, described once with the properties that diets check, such as containing gluten. Recipes refer to it rather than naming it in free text. Its name is unique in the catalogue, ignoring case and accents.
_Avoid_: Food, product, item

**Allergen** (_al·lergen_):
One of the 14 substances that EU law requires food to declare, such as cereals containing gluten, or milk.
_Avoid_: Intolerance, trace

**Animal source** (_origen animal_):
A kind of animal product an ingredient contains: meat, fish, shellfish, dairy, egg or honey. An ingredient with none is plant-based.
_Avoid_: Category, food group

**Nutrition facts** (_valors nutricionals_):
The energy and the six nutrients of the EU nutrition label (fat, saturates, carbohydrate, sugars, protein and salt), per 100 g of an ingredient.
_Avoid_: Macros, nutritional information

**Meal** (_àpat_):
One eating occasion on a given day, such as lunch or dinner.
_Avoid_: Food, sitting

**Meal plan** (_planificació_):
The assignment of recipes to the meals of a period of time.
_Avoid_: Menu, schedule, diet

**Diet** (_dieta_):
A named set of constraints and goals that guide or validate a meal plan, belonging to no particular person. It says what a meal plan must respect, never which recipe to eat on which day. A recipe fits a diet when it satisfies all its constraints; goals apply only to the days of a meal plan.
_Avoid_: Regime, nutrition plan

**Constraint** (_restricció_):
A rule that a meal plan must satisfy, which excludes an allergen or an animal source, such as gluten or meat. A recipe satisfies it when none of its ingredients contains what it excludes. Vegan and vegetarian are names for diets with such constraints, not constraints of their own.
_Avoid_: Filter, limitation

**Goal** (_objectiu_):
A daily range that a meal plan aims for on one value of the nutrition facts, with a minimum, a maximum or both, such as 1,800 to 2,200 kcal a day or at most 5 g of salt a day.
_Avoid_: Target, objective
