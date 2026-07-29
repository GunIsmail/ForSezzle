import { useEffect, useReducer, useState } from 'react';
import { calculate, fetchOperations } from '../api/client';
import { describeError } from '../api/errorMessages';
import type { Operation } from '../api/types';
import type { CalculatorAction, CalculatorState } from '../calculator/machine';
import { calculatorReducer, initialState } from '../calculator/machine';

export interface UseCalculatorResult {
  state: CalculatorState;
  operations: Operation[];
  isLoadingOperations: boolean;
  operationsError: string | null;
  dispatch: (action: CalculatorAction) => void;
}

/**
 * Connects the reducer to the API.
 *
 * The reducer decides what should happen, this hook performs the side effects:
 * loading the operation list once, and sending whichever calculation the
 * reducer has asked for.
 */
export function useCalculator(): UseCalculatorResult {
  const [state, dispatch] = useReducer(calculatorReducer, initialState);
  const [operations, setOperations] = useState<Operation[]>([]);
  const [isLoadingOperations, setIsLoadingOperations] = useState(true);
  const [operationsError, setOperationsError] = useState<string | null>(null);

  // Build the keypad from the backend. The frontend has no hardcoded list of
  // operations, so registering one on the server is enough for its button to
  // appear here.
  useEffect(() => {
    let isMounted = true;

    fetchOperations()
      .then((loaded) => {
        if (!isMounted) {
          return;
        }
        setOperations(loaded);
        setIsLoadingOperations(false);
      })
      .catch((error: unknown) => {
        if (!isMounted) {
          return;
        }
        setOperationsError(describeError(error));
        setIsLoadingOperations(false);
      });

    // Stops the response from being applied after the component is gone.
    return () => {
      isMounted = false;
    };
  }, []);

  // Send the calculation the reducer put in state.request.
  useEffect(() => {
    const request = state.request;
    if (request === null) {
      return;
    }

    let isCurrent = true;

    calculate(request.operation, request.operands)
      .then((response) => {
        if (isCurrent) {
          dispatch({ type: 'calculationSucceeded', result: response.result });
        }
      })
      .catch((error: unknown) => {
        if (isCurrent) {
          dispatch({ type: 'calculationFailed', message: describeError(error) });
        }
      });

    return () => {
      isCurrent = false;
    };
  }, [state.request]);

  return { state, operations, isLoadingOperations, operationsError, dispatch };
}
